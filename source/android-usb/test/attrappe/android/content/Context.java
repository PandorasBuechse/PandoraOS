package android.content; import java.util.*;
public class Context { public static final String USB_SERVICE = "usb"; public Object usb; public Map<BroadcastReceiver, IntentFilter> recv = new LinkedHashMap<BroadcastReceiver, IntentFilter>(); public int regFlags = -1;
 public android.content.pm.ApplicationInfo info = new android.content.pm.ApplicationInfo();
 public Context getApplicationContext() { return this; } public Object getSystemService(String s) { return usb; }
 public android.content.pm.PackageManager getPackageManager() { return new android.content.pm.PackageManager(); }
 public String getPackageName() { return "de.test"; } public android.content.pm.ApplicationInfo getApplicationInfo() { return info; }
 public Intent registerReceiver(BroadcastReceiver r, IntentFilter f) { recv.put(r, f); return null; }
 public Intent registerReceiver(BroadcastReceiver r, IntentFilter f, int fl) { recv.put(r, f); regFlags = fl; return null; }
 public void unregisterReceiver(BroadcastReceiver r) { if (recv.remove(r) == null) throw new IllegalArgumentException(); } }
