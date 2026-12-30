package dev.mygo

import android.content.Context
import android.content.pm.PackageManager

/**
 * The small icon of the app's notifications: android.notificationIcon, which
 * the manifest names, or else the launcher's. Android draws its shape alone, in
 * one color, so an opaque launcher icon shows as a filled square or circle.
 */
fun notificationIcon(c: Context): Int {
    val data = c.packageManager.getApplicationInfo(c.packageName, PackageManager.GET_META_DATA).metaData
    val icon = data?.getInt("dev.mygo.notificationIcon", 0) ?: 0
    return if (icon != 0) icon else c.applicationInfo.icon
}
