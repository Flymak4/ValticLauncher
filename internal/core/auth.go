package core

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// MSAClientID is set at build time (-ldflags) or via VALTIC_MSA_CLIENT_ID.
var MSAClientID = ""

const defaultClientID = "5cc9c47c-7e6e-4012-9ef3-b73b06d73e7a"

func clientID() string {
	if v := os.Getenv("VALTIC_MSA_CLIENT_ID"); v != "" {
		return v
	}
	if MSAClientID != "" {
		return MSAClientID
	}
	return defaultClientID
}

// Session is a signed-in player.
type Session struct {
	Name    string `json:"name"`
	UUID    string `json:"uuid"`
	Token   string `json:"token,omitempty"`
	Refresh string `json:"refresh,omitempty"`
	Expires int64  `json:"expires"`
	Skin    string `json:"skin"`
	Variant string `json:"variant"`
	Capes   []Cape `json:"capes"`
}

type Cape struct {
	ID     string `json:"id"`
	Name   string `json:"alias"`
	URL    string `json:"url"`
	Active bool   `json:"active"`
}

var accMu sync.Mutex

func accPath() string { return filepath.Join(DataDir(), "account.json") }

func LoadSession() *Session {
	b, err := os.ReadFile(accPath())
	if err != nil {
		return nil
	}
	var s Session
	if json.Unmarshal(b, &s) != nil || s.Name == "" {
		return nil
	}
	return &s
}

func SaveSession(s *Session) {
	if s != nil {
		SetMenuCapes(s.Capes)
	}
	accMu.Lock()
	defer accMu.Unlock()
	if s == nil {
		_ = os.Remove(accPath())
		return
	}
	b, _ := json.Marshal(s)
	_ = os.WriteFile(accPath(), b, 0o600)
}

type DeviceCode struct {
	UserCode        string `json:"user_code"`
	DeviceCode      string `json:"device_code"`
	VerificationURI string `json:"verification_uri"`
	Interval        int    `json:"interval"`
	ExpiresIn       int    `json:"expires_in"`
}

const msTenant = "https://login.microsoftonline.com/consumers/oauth2/v2.0/"

func StartDeviceLogin() (*DeviceCode, error) {
	var d DeviceCode
	form := url.Values{"client_id": {clientID()}, "scope": {"XboxLive.signin offline_access"}}
	err := request("POST", msTenant+"devicecode", form.Encode(), map[string]string{"Content-Type": "application/x-www-form-urlencoded"}, &d)
	if d.Interval == 0 {
		d.Interval = 5
	}
	return &d, err
}

type msToken struct {
	Access  string `json:"access_token"`
	Refresh string `json:"refresh_token"`
}

// FinishDeviceLogin polls until the player approves the code in their browser.
func FinishDeviceLogin(ctx context.Context, d *DeviceCode) (*Session, error) {
	deadline := time.Now().Add(time.Duration(d.ExpiresIn) * time.Second)
	for time.Now().Before(deadline) {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(time.Duration(d.Interval) * time.Second):
		}
		var t msToken
		form := url.Values{"grant_type": {"urn:ietf:params:oauth:grant-type:device_code"}, "client_id": {clientID()}, "device_code": {d.DeviceCode}}
		err := request("POST", msTenant+"token", form.Encode(), map[string]string{"Content-Type": "application/x-www-form-urlencoded"}, &t)
		if he, ok := err.(*HTTPError); ok && he.Code == 400 {
			continue // authorization_pending
		}
		if err != nil {
			return nil, err
		}
		return xboxChain(t)
	}
	return nil, fmt.Errorf("the sign-in code expired, try again")
}

// Refresh renews a saved session if it is near expiry.
func Refresh(s *Session) (*Session, error) {
	if s.Token != "" && time.Now().Unix() < s.Expires-120 {
		return s, nil
	}
	if s.Refresh == "" {
		return nil, fmt.Errorf("please sign in again")
	}
	var t msToken
	form := url.Values{"grant_type": {"refresh_token"}, "client_id": {clientID()}, "refresh_token": {s.Refresh}, "scope": {"XboxLive.signin offline_access"}}
	if err := request("POST", msTenant+"token", form.Encode(), map[string]string{"Content-Type": "application/x-www-form-urlencoded"}, &t); err != nil {
		return nil, fmt.Errorf("please sign in again")
	}
	return xboxChain(t)
}

func xboxChain(t msToken) (*Session, error) {
	var xbl struct {
		Token         string
		DisplayClaims struct{ Xui []struct{ Uhs string } }
	}
	if err := request("POST", "https://user.auth.xboxlive.com/user/authenticate", map[string]any{
		"Properties":   map[string]any{"AuthMethod": "RPS", "SiteName": "user.auth.xboxlive.com", "RpsTicket": "d=" + t.Access},
		"RelyingParty": "http://auth.xboxlive.com", "TokenType": "JWT"}, map[string]string{"Accept": "application/json"}, &xbl); err != nil {
		return nil, fmt.Errorf("Xbox sign-in failed: %w", err)
	}
	var xsts struct {
		Token string
	}
	if err := request("POST", "https://xsts.auth.xboxlive.com/xsts/authorize", map[string]any{
		"Properties":   map[string]any{"SandboxId": "RETAIL", "UserTokens": []string{xbl.Token}},
		"RelyingParty": "rp://api.minecraftservices.com/", "TokenType": "JWT"}, nil, &xsts); err != nil {
		return nil, fmt.Errorf("this Microsoft account has no Xbox profile or is blocked: %w", err)
	}
	if len(xbl.DisplayClaims.Xui) == 0 {
		return nil, fmt.Errorf("Xbox sign-in returned no user hash")
	}
	var mc struct {
		Access    string `json:"access_token"`
		ExpiresIn int64  `json:"expires_in"`
	}
	if err := request("POST", "https://api.minecraftservices.com/authentication/login_with_xbox", map[string]any{
		"identityToken": "XBL3.0 x=" + xbl.DisplayClaims.Xui[0].Uhs + ";" + xsts.Token}, nil, &mc); err != nil {
		return nil, fmt.Errorf("Minecraft sign-in refused (the app ID may not be approved by Minecraft yet): %w", err)
	}
	s := &Session{Token: mc.Access, Refresh: t.Refresh, Expires: time.Now().Unix() + mc.ExpiresIn}
	if err := s.loadProfile(); err != nil {
		return nil, err
	}
	SaveSession(s)
	return s, nil
}

func (s *Session) auth() map[string]string {
	return map[string]string{"Authorization": "Bearer " + s.Token}
}

func (s *Session) loadProfile() error {
	var p struct {
		ID, Name string
		Skins    []struct{ State, URL, Variant string }
		Capes    []struct{ ID, State, URL, Alias string }
	}
	if err := request("GET", "https://api.minecraftservices.com/minecraft/profile", nil, s.auth(), &p); err != nil {
		if he, ok := err.(*HTTPError); ok && he.Code == 404 {
			return fmt.Errorf("this account does not own Minecraft Java Edition")
		}
		return err
	}
	s.Name, s.UUID, s.Skin, s.Variant, s.Capes = p.Name, p.ID, "", "classic", nil
	for _, k := range p.Skins {
		if k.State == "ACTIVE" {
			s.Skin, s.Variant = k.URL, k.Variant
		}
	}
	for _, c := range p.Capes {
		s.Capes = append(s.Capes, Cape{c.ID, c.Alias, c.URL, c.State == "ACTIVE"})
	}
	return nil
}
