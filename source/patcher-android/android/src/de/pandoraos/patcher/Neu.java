package de.pandoraos.patcher;

/** Aufrufe, die jünger sind als das android-23.jar, gegen das gebaut wird. */
final class Neu {
    private Neu() { }

    /**
     * Platz für Statusleiste, Navigationsleiste, Kameraloch und Tastatur (links, oben, rechts, unten). Ab Android 15
     * zeichnet die App bis an den Rand. Darunter hält Android den Platz selbst frei, dann kommt hier 0.
     */
    static int[] raender(android.view.WindowInsets w) {
        if (android.os.Build.VERSION.SDK_INT >= 30) {
            try {
                Object i = ruf(w, "getInsets", new Class<?>[] {int.class}, 1 | 2 | 4 | 8 | 128); // Leisten, Tastatur, Kameraloch
                int[] a = new int[4];
                String[] n = {"left", "top", "right", "bottom"};
                for (int k = 0; k < 4; k++) a[k] = i.getClass().getField(n[k]).getInt(i);
                return a;
            } catch (ReflectiveOperationException e) { /* dann wie früher */ } catch (RuntimeException e) { /* ebenso */ }
        }
        return new int[] {w.getSystemWindowInsetLeft(), w.getSystemWindowInsetTop(), w.getSystemWindowInsetRight(), w.getSystemWindowInsetBottom()};
    }

    static Object ruf(Object o, String name, Class<?>[] typen, Object... werte) {
        try {
            return o.getClass().getMethod(name, typen).invoke(o, werte);
        } catch (java.lang.reflect.InvocationTargetException e) {
            throw new RuntimeException(e.getCause());
        } catch (ReflectiveOperationException e) {
            throw new RuntimeException(e);
        }
    }
}
