package android.app; import android.content.*;
public class PendingIntent { public Context c; public Intent i; public int flags;
 public static PendingIntent getBroadcast(Context c, int q, Intent i, int f) { PendingIntent p = new PendingIntent(); p.c = c; p.i = i; p.flags = f; return p; } }
