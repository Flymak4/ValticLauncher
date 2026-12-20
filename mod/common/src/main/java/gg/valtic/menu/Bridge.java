package gg.valtic.menu;

import com.google.gson.JsonObject;
import com.google.gson.JsonParser;

import java.net.URI;
import java.net.http.HttpClient;
import java.net.http.HttpRequest;
import java.net.http.HttpResponse;
import java.time.Duration;

/** Talks to the Valtic Launcher running on this PC (127.0.0.1, token-protected). */
public final class Bridge {
    private static final String PORT = System.getenv("VALTIC_PORT");
    private static final String TOKEN = System.getenv("VALTIC_TOKEN");
    private static final HttpClient HTTP = HttpClient.newBuilder().connectTimeout(Duration.ofSeconds(2)).build();

    public static volatile JsonObject state = null;
    public static volatile byte[] background = null;
    private static volatile boolean started = false;

    private Bridge() {}

    public static boolean available() {
        return PORT != null && TOKEN != null && !PORT.isEmpty();
    }

    public static synchronized void start() {
        if (started || !available()) return;
        started = true;
        Thread t = new Thread(() -> {
            int tick = 0;
            while (true) {
                try {
                    HttpResponse<String> r = HTTP.send(req("/state").GET().build(), HttpResponse.BodyHandlers.ofString());
                    if (r.statusCode() == 200) state = JsonParser.parseString(r.body()).getAsJsonObject();
                    if (background == null && tick % 5 == 0) {
                        HttpResponse<byte[]> b = HTTP.send(req("/background").GET().build(), HttpResponse.BodyHandlers.ofByteArray());
                        if (b.statusCode() == 200 && b.body().length > 100) background = b.body();
                    }
                } catch (Exception ignored) {
                }
                tick++;
                try { Thread.sleep(2000); } catch (InterruptedException e) { return; }
            }
        }, "valtic-bridge");
        t.setDaemon(true);
        t.start();
    }

    public static void action(String name) {
        if (!available()) return;
        HTTP.sendAsync(req("/action?do=" + name).POST(HttpRequest.BodyPublishers.noBody()).build(), HttpResponse.BodyHandlers.discarding());
    }

    private static HttpRequest.Builder req(String path) {
        return HttpRequest.newBuilder(URI.create("http://127.0.0.1:" + PORT + path))
                .timeout(Duration.ofSeconds(3))
                .header("X-Valtic-Token", TOKEN);
    }
}
