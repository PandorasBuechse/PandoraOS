package android.content; public class Intent { public String action, pkg; public Intent(String a) { action = a; } public Intent setPackage(String p) { pkg = p; return this; } }
