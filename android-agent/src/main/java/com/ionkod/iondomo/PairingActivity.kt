package com.ionkod.iondomo

import android.app.Activity
import android.os.Build
import android.os.Bundle
import android.provider.Settings
import android.widget.Button
import android.widget.EditText
import android.widget.LinearLayout
import android.widget.TextView
import com.ionkod.iondomo.config.SecureConfigManager
import org.json.JSONObject
import java.net.HttpURLConnection
import java.net.URL

class PairingActivity : Activity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        SecureConfigManager.initialize(applicationContext)
        val root = LinearLayout(this).apply { orientation = LinearLayout.VERTICAL; setPadding(48, 96, 48, 48) }
        val title = TextView(this).apply { text = "Parear dispositivo"; textSize = 22f }
        val hintView = TextView(this).apply { text = "Digite o codigo de 6 caracteres gerado no dashboard (/pair)." }
        val input = EditText(this).apply { hint = "CODIGO" }
        val status = TextView(this).apply { text = "" }
        val btn = Button(this).apply { text = "Parear" }
        root.addView(title); root.addView(hintView); root.addView(input); root.addView(btn); root.addView(status)
        setContentView(root)
        btn.setOnClickListener {
            val code = input.text.toString().trim()
            if (code.isEmpty()) { status.text = "Informe o codigo"; return@setOnClickListener }
            btn.isEnabled = false; status.text = "Pareando..."
            Thread {
                val msg = try {
                    val deviceId = Settings.Secure.getString(contentResolver, Settings.Secure.ANDROID_ID) ?: "unknown"
                    val body = JSONObject()
                        .put("code", code)
                        .put("device_id", deviceId)
                        .put("device_name", Build.MODEL)
                        .put("device_model", Build.MODEL)
                    // TODO(#54): centralizar base URL no SecureConfigManager
                    val conn = URL("http://192.168.3.109:8080/api/v1/auth/device-pair/claim")
                        .openConnection() as HttpURLConnection
                    conn.requestMethod = "POST"
                    conn.doOutput = true
                    conn.setRequestProperty("Content-Type", "application/json")
                    conn.connectTimeout = 10000; conn.readTimeout = 10000
                    conn.outputStream.write(body.toString().toByteArray())
                    if (conn.responseCode != 200 && conn.responseCode != 201) {
                        "HTTP " + conn.responseCode
                    } else {
                        val resp = JSONObject(conn.inputStream.bufferedReader().readText())
                        val token = resp.optString("auth_token").ifEmpty { resp.optString("token") }
                        if (token.isEmpty()) "resposta sem token"
                        else { SecureConfigManager.setDeviceToken(token); "OK" }
                    }
                } catch (e: Exception) { "erro: " + e.message }
                runOnUiThread {
                    if (msg == "OK") { status.text = "Pareado!"; finish() }
                    else { status.text = msg; btn.isEnabled = true }
                }
            }.start()
        }
    }
}
