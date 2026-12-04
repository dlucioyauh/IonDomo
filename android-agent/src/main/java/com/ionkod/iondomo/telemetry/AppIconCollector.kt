package com.ionkod.iondomo.telemetry

import com.ionkod.iondomo.net.DeviceAuth

import android.app.AppOpsManager
import android.app.usage.UsageStatsManager
import android.content.Context
import android.content.pm.ApplicationInfo
import android.content.pm.PackageManager
import android.graphics.Bitmap
import android.graphics.Canvas
import android.graphics.drawable.Drawable
import android.util.Base64
import android.util.Log
import android.provider.Settings
import org.json.JSONArray
import org.json.JSONObject
import java.io.ByteArrayOutputStream
import java.net.HttpURLConnection
import java.net.URL

object AppIconCollector {
    private const val TAG = "IonDomo_Catalog"
    private const val PREFS = "icon_catalog_prefs"
    private const val SENT_KEY = "catalog_sent_v5"

    fun collectAndSendOnce(context: Context, backendUrl: String) {
        Log.i(TAG, ">>> v5 INICIADO (apps usados + nao-system) <<<")
        val prefs = context.getSharedPreferences(PREFS, Context.MODE_PRIVATE)
        if (prefs.getBoolean(SENT_KEY, false)) {
            Log.i(TAG, "Ja enviado (v5). Abortando.")
            return
        }

        Thread {
            try {
                // 1. Descobrir quais apps o filho REALMENTE usou (ultimas 24h)
                val usm = context.getSystemService(Context.USAGE_STATS_SERVICE) as UsageStatsManager
                val end = System.currentTimeMillis()
                val start = end - (1000L * 60 * 60 * 24)
                val usedPkgs = usm.queryUsageStats(UsageStatsManager.INTERVAL_DAILY, start, end)
                    .filter { it.totalTimeInForeground > 0 }
                    .map { it.packageName }
                    .toSet()
                Log.i(TAG, "Apps USADOS nas ultimas 24h: ${usedPkgs.size}")

                // 2. Cruzar com PackageManager para pegar label + flag de sistema
                val pm = context.packageManager
                val array = JSONArray()
                var skippedSystem = 0
                var skippedUnused = 0

                for (pkg in usedPkgs) {
                    val info = try { pm.getApplicationInfo(pkg, 0) } catch (e: Exception) { null }
                    if (info == null) continue
                    val isSystem = (info.flags and ApplicationInfo.FLAG_SYSTEM) != 0
                    if (isSystem) { skippedSystem++; continue }

                    val icon = drawableToBase64(pm, info)
                    array.put(JSONObject().apply {
                        put("app_name", pkg)
                        put("is_system", false)
                        put("icon_base64", icon)
                    })
                }
                Log.i(TAG, "Filtragem: usados=${usedPkgs.size}, ignorados_system=$skippedSystem, enviados=${array.length()}")

                if (array.length() == 0) {
                    Log.w(TAG, "Nenhum app nao-system usado. Nada a enviar.")
                    return@Thread
                }

                val deviceId = Settings.Secure.getString(context.contentResolver, Settings.Secure.ANDROID_ID) ?: "unknown"
                val body = JSONObject().apply {
                    put("device_id", deviceId)
                    put("apps", array)
                }.toString()
                Log.i(TAG, "Payload final: ${array.length()} apps, ${body.length} bytes")

                val conn = URL("$backendUrl/api/v1/app-catalog").openConnection() as HttpURLConnection
                conn.requestMethod = "POST"
                conn.doOutput = true
                conn.setRequestProperty("Content-Type", "application/json")
                DeviceAuth.apply(conn)
                conn.connectTimeout = 30000
                conn.readTimeout = 30000
                conn.outputStream.use { it.write(body.toByteArray()) }

                val code = conn.responseCode
                // CRITICO: em erro, o corpo esta no errorStream, NAO no inputStream
                val resp = (if (code in 200..299) conn.inputStream else conn.errorStream)
                    ?.bufferedReader()?.use { it.readText() } ?: ""
                Log.i(TAG, "Resposta: code=$code body=$resp")

                if (code in 200..299) {
                    prefs.edit().putBoolean(SENT_KEY, true).apply()
                    Log.i(TAG, "✅ CATÁLOGO SALVO!")
                } else {
                    Log.e(TAG, "❌ Backend rejeitou: $code")
                }
            } catch (e: Exception) {
                Log.e(TAG, "❌ FALHA NO ENVIO", e)
            }
        }.start()
    }

    private fun drawableToBase64(pm: PackageManager, info: ApplicationInfo): String {
        return try {
            val d = pm.getApplicationIcon(info)
            val size = 72
            val bmp = Bitmap.createBitmap(size, size, Bitmap.Config.ARGB_8888)
            val canvas = Canvas(bmp)
            d.setBounds(0, 0, size, size)
            d.draw(canvas)
            val baos = ByteArrayOutputStream()
            bmp.compress(Bitmap.CompressFormat.PNG, 85, baos)
            Base64.encodeToString(baos.toByteArray(), Base64.NO_WRAP)
        } catch (e: Exception) { "" }
    }
}
