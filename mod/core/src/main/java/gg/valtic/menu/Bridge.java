package gg.valtic.menu;

import java.net.URI;
import java.net.http.HttpClient;
import java.net.http.HttpRequest;
import java.net.http.HttpResponse;
import java.net.URLEncoder;
import java.nio.charset.StandardCharsets;
import java.time.Duration;

/** Talks to the Valtic Launcher running on this PC (127.0.0.1, token-protected). */
public final class Bridge {
    private static final String PORT = System.getenv("VALTIC_PORT");
    private static final String TOKEN = System.getenv("VALTIC_TOKEN");
    private static final HttpClient HTTP = HttpClient.newBuilder().connectTimeout(Duration.ofSeconds(2)).build();

    private Bridge() {}

    public static boolean available() {
        return PORT != null && TOKEN != null && !PORT.isEmpty();
    }

    public static HttpResponse<String> get(String path) {
        try {
            return HTTP.send(req(path).GET().build(), HttpResponse.BodyHandlers.ofString());
        } catch (Exception e) {
            return null;
        }
    }

    public static HttpResponse<byte[]> getBytes(String path) {
        try {
            return HTTP.send(req(path).GET().build(), HttpResponse.BodyHandlers.ofByteArray());
        } catch (Exception e) {
            return null;
        }
    }

    public static void action(String name) {
        if (!available()) return;
        HTTP.sendAsync(req("/action?do=" + URLEncoder.encode(name, StandardCharsets.UTF_8))
                .POST(HttpRequest.BodyPublishers.noBody()).build(), HttpResponse.BodyHandlers.discarding())
                .thenRun(MenuClient::kick);
    }

    private static HttpRequest.Builder req(String path) {
        return HttpRequest.newBuilder(URI.create("http://127.0.0.1:" + PORT + path))
                .timeout(Duration.ofSeconds(8))
                .header("X-Valtic-Token", TOKEN);
    }
}
