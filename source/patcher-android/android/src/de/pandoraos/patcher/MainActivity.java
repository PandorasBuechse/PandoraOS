package de.pandoraos.patcher;

import android.Manifest;
import android.app.Activity;
import android.content.ActivityNotFoundException;
import android.content.ComponentName;
import android.content.Context;
import android.content.Intent;
import android.content.MutableContextWrapper;
import android.content.ServiceConnection;
import android.content.SharedPreferences;
import android.net.Uri;
import android.os.Build;
import android.os.Bundle;
import android.os.IBinder;
import android.view.View;
import android.view.ViewGroup;
import android.view.WindowInsets;
import android.view.WindowManager;
import android.webkit.RenderProcessGoneDetail;
import android.webkit.ValueCallback;
import android.webkit.WebChromeClient;
import android.webkit.WebResourceRequest;
import android.webkit.WebSettings;
import android.webkit.WebView;
import android.webkit.WebViewClient;
import android.widget.FrameLayout;
import android.widget.TextView;

/** Zeigt die Seite des Patcher-Kerns. Die Arbeit selbst macht der PatcherService. */
public final class MainActivity extends Activity implements PatcherService.Fenster {
    private static final int DATEI = 1, SPEICHER = 2, NOTIZEN = 3;

    /** Arbeitet die Seite an einem Gerät, überlebt sie das Ende des Fensters (weggewischt, Speicher knapp); das nächste Fenster übernimmt sie. */
    private static WebView weiter;
    private static String weiterUrl;
    private static boolean arbeit;
    private boolean geerbt;

    private WebView web;
    private PatcherService dienst;
    private String url;
    private ValueCallback<Uri[]> datei;

    private final ServiceConnection leitung = new ServiceConnection() {
        public void onServiceConnected(ComponentName n, IBinder b) {
            dienst = ((PatcherService.Zugang) b).dienst();
            dienst.setzeFenster(MainActivity.this);
        }
        public void onServiceDisconnected(ComponentName n) { dienst = null; }
    };

    @Override
    protected void onCreate(Bundle b) {
        super.onCreate(b);
        if (weiter != null) {
            web = weiter;
            url = weiterUrl;
            weiter = null;
            ((MutableContextWrapper) web.getContext()).setBaseContext(this);
            verbinden();
            // Eine Seite aus einem früheren Fenster kann keine Auswahllisten öffnen (Android hängt sie an das alte):
            // Sie zeigt nur noch die Arbeit und ihr Ergebnis, der nächste Schritt bekommt eine frische.
            geerbt = true;
            web.evaluateJavascript("document.querySelectorAll('select').forEach(function (e) { e.style.pointerEvents = 'none'; })", null);
        } else neueSeite();
        Intent i = new Intent(this, PatcherService.class);
        startService(i);
        bindService(i, leitung, Context.BIND_AUTO_CREATE);
    }

    @Override protected void onNewIntent(Intent i) { super.onNewIntent(i); setIntent(i); } // Kartenleser angesteckt: die Seite sieht ihn selbst

    /** Bleibt für Chromium sichtbar, solange gearbeitet wird: Sonst bremst es die Uhr der Seite, während das Gerät auf sie wartet. */
    private static final class Seite extends WebView {
        Seite(Context c) { super(c); }
        @Override protected void onWindowVisibilityChanged(int v) { super.onWindowVisibilityChanged(arbeit ? VISIBLE : v); }
        void nachholen() { super.onWindowVisibilityChanged(getWindowVisibility()); }
    }

    private void neueSeite() {
        web = new Seite(new MutableContextWrapper(this));
        web.setBackgroundColor(0xFF07050E);
        WebSettings s = web.getSettings();
        s.setJavaScriptEnabled(true);
        s.setAllowFileAccess(false);
        s.setGeolocationEnabled(false);
        s.setSaveFormData(false);
        s.setCacheMode(WebSettings.LOAD_NO_CACHE);
        // 2: IMPORTANT, auch wenn die App nicht zu sehen ist
        Neu.ruf(web, "setRendererPriorityPolicy", new Class<?>[] {int.class, boolean.class}, 2, false);
        verbinden();
    }

    private void verbinden() {
        web.setWebViewClient(new WebViewClient() {
            /* Aufruf ab Android 7 */
            public boolean shouldOverrideUrlLoading(final WebView v, WebResourceRequest r) {
                final Uri u = r.getUrl();
                if (nachDraussen(u)) return true;
                if (!geerbt) return false;
                geerbt = false;
                v.post(new Runnable() { public void run() {
                    if (v != web || isDestroyed()) return;
                    neueSeite();
                    web.loadUrl(u.toString());
                    v.destroy();
                } });
                return true;
            }

            /* Aufruf ab Android 8. Android hat die Seite aus Speichermangel beendet: neu aufbauen, der Kern läuft weiter. */
            public boolean onRenderProcessGone(WebView v, RenderProcessGoneDetail d) {
                if (v != web) return true;
                ((ViewGroup) v.getParent()).removeView(v);
                v.destroy();
                geerbt = false;
                neueSeite();
                if (url != null) web.loadUrl(url);
                return true;
            }
        });
        web.setWebChromeClient(new WebChromeClient() {
            @Override
            public boolean onShowFileChooser(WebView v, ValueCallback<Uri[]> cb, FileChooserParams p) {
                if (datei != null) datei.onReceiveValue(null);
                datei = cb;
                try {
                    startActivityForResult(new Intent(Intent.ACTION_OPEN_DOCUMENT).addCategory(Intent.CATEGORY_OPENABLE).setType("*/*")
                            .putExtra(Intent.EXTRA_ALLOW_MULTIPLE, p.getMode() == FileChooserParams.MODE_OPEN_MULTIPLE), DATEI);
                } catch (ActivityNotFoundException e) {
                    datei = null;
                    return false;
                }
                return true;
            }
        });
        zeigeInhalt(web);
    }

    /** Hält Leisten, Kameraloch und Tastatur frei; der Streifen dahinter bleibt nachtfarben. */
    private void zeigeInhalt(View v) {
        FrameLayout rahmen = new FrameLayout(this);
        rahmen.setBackgroundColor(0xFF07050E);
        rahmen.addView(v, new FrameLayout.LayoutParams(-1, -1));
        rahmen.setOnApplyWindowInsetsListener(new View.OnApplyWindowInsetsListener() {
            public WindowInsets onApplyWindowInsets(View r, WindowInsets w) {
                if (Build.VERSION.SDK_INT < 35) return r.onApplyWindowInsets(w);
                int[] a = Neu.raender(w);
                r.setPadding(a[0], a[1], a[2], a[3]);
                return w.consumeSystemWindowInsets(); // die Seite soll den Platz nicht noch einmal abziehen
            }
        });
        setContentView(rahmen);
    }

    /** Nur die eigene Seite bleibt in der App, Links gehen in den Browser. */
    private boolean nachDraussen(Uri u) {
        if (url != null && u.toString().startsWith(url.substring(0, url.indexOf("/handy.html")))) return false;
        if ("https".equals(u.getScheme())) {
            try {
                startActivity(new Intent(Intent.ACTION_VIEW, u).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK));
            } catch (ActivityNotFoundException e) { /* kein Browser */ }
        }
        return true;
    }

    @Override
    protected void onActivityResult(int was, int wie, Intent i) {
        if (was != DATEI || datei == null) return;
        Uri[] u = null;
        if (wie == RESULT_OK && i != null) {
            if (i.getClipData() != null) { // mehrere auf einmal
                u = new Uri[i.getClipData().getItemCount()];
                for (int k = 0; k < u.length; k++) u[k] = i.getClipData().getItemAt(k).getUri();
            } else if (i.getData() != null) u = new Uri[] {i.getData()};
        }
        datei.onReceiveValue(u);
        datei = null;
    }

    @Override
    public void onRequestPermissionsResult(int was, String[] p, int[] r) {
        if (was == SPEICHER && dienst != null) dienst.speicherBeantwortet();
    }

    /** Zurück: schließt erst ein offenes Fenster der Seite. Läuft etwas, geht die App nur in den Hintergrund. */
    @Override
    public void onBackPressed() {
        if (url == null) { super.onBackPressed(); return; }
        web.evaluateJavascript("!!(window.zurueck && window.zurueck())", new ValueCallback<String>() {
            public void onReceiveValue(String s) {
                if ("true".equals(s)) return;
                if (dienst != null && dienst.arbeitet()) moveTaskToBack(true);
                else finish();
            }
        });
    }

    @Override
    protected void onDestroy() {
        if (dienst != null) dienst.fensterZu();
        unbindService(leitung);
        if (arbeit && url != null) {
            ((ViewGroup) web.getParent()).removeView(web);
            web.setWebViewClient(new WebViewClient() {
                /* Aufruf ab Android 8 */
                public boolean onRenderProcessGone(WebView v, RenderProcessGoneDetail d) {
                    if (v == weiter) weiter = null;
                    v.destroy();
                    return true;
                }
            });
            web.setWebChromeClient(null);
            ((MutableContextWrapper) web.getContext()).setBaseContext(getApplicationContext());
            weiter = web;
            weiterUrl = url;
        } else web.destroy();
        super.onDestroy();
    }

    // ---- PatcherService.Fenster ----

    public void zeige(String u) {
        if (u.equals(url)) return;
        url = u;
        web.loadUrl(u);
    }

    public void laeuft(boolean an) {
        arbeit = an;
        if (!an) ((Seite) web).nachholen();
        if (an) getWindow().addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON);
        else getWindow().clearFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON);
    }

    /** Die Arbeit endet (oder beginnt), während kein Fenster da ist. Die Seite bleibt mit ihrem Ergebnis für das nächste stehen. */
    static void ohneFenster(boolean an) { arbeit = an; }

    public void kaputt(String grund) {
        url = null;
        TextView t = new TextView(this);
        t.setPadding(60, 160, 60, 60);
        t.setTextSize(18);
        t.setTextColor(0xFFEEF7FF);
        t.setText("PandoraOS Patcher cannot run on this phone.\n\n" + grund);
        zeigeInhalt(t);
    }

    public void frageSpeicher() {
        requestPermissions(new String[] {Manifest.permission.WRITE_EXTERNAL_STORAGE}, SPEICHER);
    }

    /** Einmal, ab Android 13: damit der Fortschritt auch außerhalb der App zu sehen ist. Nein ist in Ordnung. */
    public void frageNotiz() {
        SharedPreferences m = getPreferences(MODE_PRIVATE);
        if (Build.VERSION.SDK_INT < 33 || m.getBoolean("notiz", false)) return;
        m.edit().putBoolean("notiz", true).apply();
        requestPermissions(new String[] {"android.permission.POST_NOTIFICATIONS"}, NOTIZEN);
    }
}
