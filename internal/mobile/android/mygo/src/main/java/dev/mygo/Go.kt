// The way between Go and the host. Go runs on a thread of its own and
// makes its calls (HostCalls) on the UI thread, through Host.call; events
// go to Go through MyGoNative.event.

package dev.mygo

import android.content.Context
import android.os.Looper
import android.view.Surface

/**
 * A new library of the app's Go code, which mygo dev pushed to a debuggable app
 * instead of building and installing it again.
 */
object DevLibrary {
    var path: String? = null

    fun find(c: android.content.Context) {
        if (c.applicationInfo.flags and android.content.pm.ApplicationInfo.FLAG_DEBUGGABLE == 0) return
        val f = java.io.File(c.filesDir, "mygo-dev/libmygoapp.so")
        if (f.exists()) path = f.absolutePath
    }
}

/**
 * The environment mygo dev starts a debuggable app with. adb writes it with
 * run-as into a file of the app's own, a variable a line, and the Intent that
 * starts the app says which file. The Activity is exported, so an Intent may come
 * from any app: it gives a name alone, a random one that no other app knows.
 */
object DevEnvironment {
    private val NAME = Regex("[0-9a-f]{32}")

    /** The lines of the file with this name. No start leaves a file for the next. */
    fun take(c: Context, name: String?): List<String> {
        if (c.applicationInfo.flags and android.content.pm.ApplicationInfo.FLAG_DEBUGGABLE == 0) return emptyList()
        // Not in filesDir, which backups hold.
        val dir = java.io.File(c.noBackupFilesDir, "mygo-env")
        return try {
            val f = if (name != null && NAME.matches(name)) java.io.File(dir, name) else null
            if (f != null && f.isFile) f.readLines() else emptyList()
        } catch (e: java.io.IOException) {
            android.util.Log.w("mygo", "mygo-env: ${e.message}")
            emptyList()
        } finally {
            dir.deleteRecursively()
        }
    }
}

/** The Go library's native methods (jni_android.c in internal/mobile). */
object MyGoNative {
    init {
        val dev = DevLibrary.path
        if (dev != null) System.load(dev) else System.loadLibrary("mygoapp")
    }

    /**
     * Starts Go's main function on a thread of its own. UI thread, once. C keeps
     * the application's context for the app's C libraries (mygo.AndroidContext).
     */
    @JvmStatic external fun start(app: Context)

    /** Sends an encoded event; for an event Go answers, waits for the answer. */
    @JvmStatic external fun event(msg: ByteArray, onUI: Boolean): ByteArray?

    /** Runs the calls Go made. UI thread. */
    @JvmStatic external fun drain()

    /** The ANativeWindow of a surface, which Go draws into; 0 for none. */
    @JvmStatic external fun nativeWindow(surface: Surface): Long

    @JvmStatic external fun releaseNativeWindow(window: Long)
}

/** What JNI calls of the host: Go's calls, on the UI thread. */
object Host {
    @JvmStatic
    fun call(msg: ByteArray): ByteArray? = dispatchCall(HostImpl, msg)
}

object Go {
    private fun onUI() = Looper.myLooper() == Looper.getMainLooper()

    /** Sends an event Go does not answer. */
    fun send(msg: ByteArray) {
        MyGoNative.event(msg, onUI())
    }

    /** Sends an event and returns Go's answer, null when Go gives none. */
    fun ask(msg: ByteArray): WireReader? = MyGoNative.event(msg, onUI())?.let { WireReader(it) }
}
