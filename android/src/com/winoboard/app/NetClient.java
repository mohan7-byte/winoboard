package com.winoboard.app;

import android.content.Context;
import android.net.wifi.WifiManager;

import org.json.JSONObject;

import java.io.ByteArrayOutputStream;
import java.io.InputStream;
import java.io.OutputStream;
import java.net.DatagramPacket;
import java.net.DatagramSocket;
import java.net.HttpURLConnection;
import java.net.InetAddress;
import java.net.InterfaceAddress;
import java.net.NetworkInterface;
import java.net.SocketTimeoutException;
import java.net.URL;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.Enumeration;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

final class NetClient {
    static final int DEFAULT_PORT = 45821;
    static final int DISCOVERY_PORT = 45822;
    private static final String DISCOVER_MAGIC = "WINOBOARD_DISCOVER";

    static final class DiscoveredPC {
        final String ip;
        final int port;
        final String name;

        DiscoveredPC(String ip, int port, String name) {
            this.ip = ip;
            this.port = port;
            this.name = name;
        }
    }

    private NetClient() {}

    static List<DiscoveredPC> discoverPCs(Context context) {
        Map<String, DiscoveredPC> found = new LinkedHashMap<>();
        WifiManager.MulticastLock lock = null;
        DatagramSocket socket = null;
        try {
            WifiManager wm = (WifiManager) context.getApplicationContext().getSystemService(Context.WIFI_SERVICE);
            if (wm != null) {
                lock = wm.createMulticastLock("winoboard-discover");
                lock.setReferenceCounted(false);
                lock.acquire();
            }

            socket = new DatagramSocket();
            socket.setBroadcast(true);
            socket.setSoTimeout(250);

            byte[] payload = DISCOVER_MAGIC.getBytes(StandardCharsets.UTF_8);
            List<InetAddress> targets = new ArrayList<>();
            try {
                targets.add(InetAddress.getByName("255.255.255.255"));
            } catch (Exception ignored) {}

            try {
                Enumeration<NetworkInterface> ifaces = NetworkInterface.getNetworkInterfaces();
                while (ifaces != null && ifaces.hasMoreElements()) {
                    NetworkInterface nif = ifaces.nextElement();
                    if (!nif.isUp() || nif.isLoopback()) continue;
                    for (InterfaceAddress ia : nif.getInterfaceAddresses()) {
                        InetAddress bcast = ia.getBroadcast();
                        if (bcast != null && !targets.contains(bcast)) {
                            targets.add(bcast);
                        }
                    }
                }
            } catch (Exception ignored) {}

            // Send two quick waves to handle brief Wi-Fi packet drops.
            for (int wave = 0; wave < 2; wave++) {
                for (InetAddress target : targets) {
                    try {
                        socket.send(new DatagramPacket(payload, payload.length, target, DISCOVERY_PORT));
                    } catch (Exception ignored) {}
                }
                if (wave == 0) {
                    try { Thread.sleep(80); } catch (InterruptedException ignored) {}
                }
            }

            byte[] buf = new byte[512];
            long deadline = System.currentTimeMillis() + 1300;
            while (System.currentTimeMillis() < deadline) {
                try {
                    DatagramPacket pkt = new DatagramPacket(buf, buf.length);
                    socket.receive(pkt);
                    String body = new String(pkt.getData(), 0, pkt.getLength(), StandardCharsets.UTF_8);
                    JSONObject obj = new JSONObject(body);
                    if ("winoboard".equals(obj.optString("app"))) {
                        String ip = pkt.getAddress().getHostAddress();
                        int port = obj.optInt("port", DEFAULT_PORT);
                        String name = obj.optString("name", ip);
                        if (ip != null && !found.containsKey(ip)) {
                            found.put(ip, new DiscoveredPC(ip, port, name));
                        }
                    }
                } catch (SocketTimeoutException ignored) {
                    if (!found.isEmpty()) {
                        break;
                    }
                } catch (Exception ignored) {}
            }
        } catch (Exception ignored) {
        } finally {
            if (socket != null) socket.close();
            if (lock != null && lock.isHeld()) {
                try { lock.release(); } catch (Exception ignored) {}
            }
        }
        return new ArrayList<>(found.values());
    }

    static String ping(String host, int port) {
        if (host == null || host.isEmpty()) return null;
        HttpURLConnection conn = null;
        try {
            URL url = new URL("http://" + host + ":" + port + "/ping");
            conn = (HttpURLConnection) url.openConnection();
            conn.setRequestMethod("GET");
            conn.setConnectTimeout(750);
            conn.setReadTimeout(900);
            conn.setUseCaches(false);
            if (conn.getResponseCode() != 200) {
                drainQuietly(conn.getErrorStream());
                return null;
            }
            String resp = readAll(conn.getInputStream());
            JSONObject obj = new JSONObject(resp);
            if ("winoboard".equals(obj.optString("app"))) {
                return obj.optString("name", host);
            }
            return null;
        } catch (Exception e) {
            if (conn != null) conn.disconnect();
            return null;
        }
    }

    static boolean sendText(String host, int port, String text, boolean enter) {
        try {
            JSONObject obj = new JSONObject();
            obj.put("text", text);
            obj.put("enter", enter);
            return postJSON(host, port, "/type", obj.toString());
        } catch (Exception e) {
            return false;
        }
    }

    static boolean sendKey(String host, int port, String key) {
        try {
            JSONObject obj = new JSONObject();
            obj.put("key", key);
            return postJSON(host, port, "/key", obj.toString());
        } catch (Exception e) {
            return false;
        }
    }

    private static boolean postJSON(String host, int port, String path, String json) {
        if (host == null || host.isEmpty()) return false;
        HttpURLConnection conn = null;
        try {
            byte[] data = json.getBytes(StandardCharsets.UTF_8);
            URL url = new URL("http://" + host + ":" + port + path);
            conn = (HttpURLConnection) url.openConnection();
            conn.setRequestMethod("POST");
            conn.setDoOutput(true);
            conn.setConnectTimeout(1500);
            conn.setReadTimeout(2500);
            conn.setUseCaches(false);
            conn.setFixedLengthStreamingMode(data.length);
            conn.setRequestProperty("Content-Type", "application/json; charset=utf-8");

            try (OutputStream os = conn.getOutputStream()) {
                os.write(data);
                os.flush();
            }
            int code = conn.getResponseCode();
            if (code >= 200 && code < 300) {
                drainQuietly(conn.getInputStream());
                return true;
            }
            drainQuietly(conn.getErrorStream());
            return false;
        } catch (Exception e) {
            if (conn != null) conn.disconnect();
            return false;
        }
    }

    private static String readAll(InputStream is) throws Exception {
        if (is == null) return "";
        try (InputStream in = is; ByteArrayOutputStream out = new ByteArrayOutputStream()) {
            byte[] buf = new byte[512];
            int n;
            while ((n = in.read(buf)) != -1) {
                out.write(buf, 0, n);
            }
            return out.toString("UTF-8");
        }
    }

    private static void drainQuietly(InputStream is) {
        if (is == null) return;
        try (InputStream in = is) {
            byte[] buf = new byte[256];
            while (in.read(buf) != -1) {
                // Keep socket reusable in HTTP pool
            }
        } catch (Exception ignored) {}
    }
}
