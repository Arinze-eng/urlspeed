# ProGuard rules for NATProxy

# ===== Flutter =====
-keep class io.flutter.app.** { *; }
-keep class io.flutter.plugin.** { *; }
-keep class io.flutter.util.** { *; }
-keep class io.flutter.view.** { *; }
-keep class io.flutter.** { *; }
-keep class io.flutter.plugins.** { *; }

# ===== Play Core (referenced by Flutter but not always included) =====
-dontwarn com.google.android.play.core.splitcompat.SplitCompatApplication
-dontwarn com.google.android.play.core.**

# ===== Go Mobile (gomobile .aar) =====
-keep class golib.** { *; }
-keep class com.example.natproxy.** { *; }
-dontwarn golib.**

# ===== Gson / JSON =====
-keepattributes Signature
-keepattributes *Annotation*
-keep class sun.misc.Unsafe { *; }

# ===== Keep serializable models =====
-keepclassmembers class * implements java.io.Serializable {
    static final long serialVersionUID;
    !static !transient <fields>;
    private void writeObject(java.io.ObjectOutputStream);
    private void readObject(java.io.ObjectInputStream);
}

# ===== AndroidX =====
-keep class androidx.** { *; }
-dontwarn androidx.**

# ===== Keep native methods =====
-keepclasseswithmembernames class * { native <methods>; }

# ===== Keep enums =====
-keepclassmembers enum * {
    public static **[] values();
    public static ** valueOf(java.lang.String);
}

# ===== Keep parcelable =====
-keepclassmembers class * implements android.os.Parcelable {
    public static final ** CREATOR;
}