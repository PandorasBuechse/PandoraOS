package de.pandoraos.patcher;

import java.io.BufferedReader;
import java.io.File;
import java.io.IOException;
import java.io.InputStream;
import java.io.InputStreamReader;
import java.io.OutputStream;
import java.util.List;
import java.util.Map;

/**
 * Startet den Patcher-Kern (Go-Programm) und beantwortet seine Fragen über stdin und stdout.
 * Je Zeile eine Nachricht, Felder durch Tab getrennt, siehe handy_bridge.go. Kommt ohne Android aus.
 */
public final class Kern {
    public interface Host {
        /** Antwort auf eine Frage des Kerns; eine Ausnahme geht mit ihrem Text zurück. Eigener Thread. */
        List<String> frage(String was, String[] f) throws Exception;
        void bereit(String url);
        /** zustand: run, done, fail, idle; prozent -1: unbekannt */
        void arbeit(String zustand, String text, int prozent);
        void protokoll(String zeile);
        void beendet();
    }

    private final Host host;
    private final Process p;
    private final OutputStream zu;
    private volatile boolean gewollt;

    public Kern(File programm, Map<String, String> umgebung, Host host) throws IOException {
        this.host = host;
        ProcessBuilder b = new ProcessBuilder(programm.getPath());
        b.environment().putAll(umgebung);
        p = b.start();
        zu = p.getOutputStream();
        faden("Kern-Protokoll", new Runnable() { public void run() { protokoll(); } });
        faden("Kern", new Runnable() { public void run() { lesen(); } });
    }

    public void beenden() {
        gewollt = true;
        try { zu.close(); } catch (IOException e) { /* schon weg */ }
        p.destroy();
    }

    private static void faden(String name, Runnable r) {
        Thread t = new Thread(r, name);
        t.setDaemon(true);
        t.start();
    }

    private void protokoll() {
        try {
            BufferedReader r = leser(p.getErrorStream());
            for (String s; (s = r.readLine()) != null; ) host.protokoll(s);
        } catch (IOException e) { /* zu Ende */ }
    }

    private static BufferedReader leser(InputStream s) throws IOException {
        return new BufferedReader(new InputStreamReader(s, "UTF-8"));
    }

    private void lesen() {
        try {
            BufferedReader r = leser(p.getInputStream());
            for (String s; (s = r.readLine()) != null; ) {
                final String[] f = s.split("\t", -1);
                for (int i = 0; i < f.length; i++) f[i] = ein(f[i]);
                if (f.length < 2) continue;
                if (f[0].equals("0")) {
                    if (f[1].equals("ready") && f.length > 2) host.bereit(f[2]);
                    if (f[1].equals("job") && f.length > 4) host.arbeit(f[2], f[3], Integer.parseInt(f[4]));
                    continue;
                }
                faden("Kern-Frage", new Runnable() { public void run() { antworten(f); } });
            }
        } catch (IOException e) {
            /* zu Ende */
        } finally {
            if (!gewollt) host.beendet();
        }
    }

    private void antworten(String[] f) {
        StringBuilder a = new StringBuilder(f[0]);
        try {
            String[] rest = new String[f.length - 2];
            System.arraycopy(f, 2, rest, 0, rest.length);
            List<String> l = host.frage(f[1], rest);
            a.append("\tok");
            if (l != null) for (String x : l) a.append('\t').append(aus(x));
        } catch (Throwable e) {
            String t = e.getMessage();
            a.setLength(0);
            a.append(f[0]).append("\terr\t").append(aus(t == null || t.isEmpty() ? e.toString() : t));
        }
        try {
            byte[] b = a.append('\n').toString().getBytes("UTF-8");
            synchronized (zu) {
                zu.write(b);
                zu.flush();
            }
        } catch (IOException e) { /* der Kern ist weg, beendet() sagt es */ }
    }

    static String aus(String s) {
        return s == null ? "" : s.replace("\\", "\\\\").replace("\t", "\\t").replace("\n", "\\n").replace("\r", "\\r");
    }

    static String ein(String s) {
        if (s.indexOf('\\') < 0) return s;
        StringBuilder b = new StringBuilder();
        for (int i = 0; i < s.length(); i++) {
            char c = s.charAt(i);
            if (c == '\\' && i + 1 < s.length()) {
                c = s.charAt(++i);
                if (c == 't') c = '\t';
                else if (c == 'n') c = '\n';
                else if (c == 'r') c = '\r';
            }
            b.append(c);
        }
        return b.toString();
    }
}
