package com.ionkod.iondomo

import android.app.Activity
import com.ionkod.iondomo.config.SecureConfigManager
import android.os.Bundle
import android.widget.Button
import android.widget.LinearLayout
import android.widget.RadioButton
import android.widget.RadioGroup
import android.widget.TextView
import android.widget.Toast
import org.json.JSONArray
import org.json.JSONObject
import java.net.HttpURLConnection
import java.net.URL

class BibleUnlockActivity : Activity() {
    private var questions = JSONArray()
    private var idx = 0
    private val answers = mutableListOf<Pair<Int, Int>>()
    private var book = ""
    private var chapter = 0
    private var appName = ""
    private lateinit var prompt: TextView
    private lateinit var group: RadioGroup
    private lateinit var next: Button

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        appName = intent.getStringExtra("app_name") ?: ""
        val root = LinearLayout(this).apply { orientation = LinearLayout.VERTICAL; setPadding(48, 96, 48, 48) }
        prompt = TextView(this).apply { textSize = 18f }
        group = RadioGroup(this)
        next = Button(this).apply { text = "Proxima" }
        root.addView(TextView(this).apply { text = "IonDomo - Desbloqueio Biblico"; textSize = 22f })
        root.addView(prompt); root.addView(group); root.addView(next)
        setContentView(root)
        next.setOnClickListener { onNext() }
        loadQuiz()
    }

    private fun loadQuiz() {
        Thread {
            try {
                val conn = URL("http://192.168.3.109:8080/api/v1/bible/next").openConnection() as HttpURLConnection
                val j = JSONObject(conn.inputStream.bufferedReader().readText())
                book = j.getString("book"); chapter = j.getInt("chapter"); questions = j.getJSONArray("questions")
                runOnUiThread { showQuestion() }
            } catch (e: Exception) {
                runOnUiThread { prompt.text = "Erro ao carregar quiz: ${e.message}"; next.isEnabled = false }
            }
        }.start()
    }

    private fun showQuestion() {
        if (idx >= questions.length()) { submit(); return }
        val q = questions.getJSONObject(idx)
        prompt.text = "(${idx + 1}/${questions.length()}) " + q.getString("question")
        group.removeAllViews()
        val opts = q.getJSONArray("options")
        for (i in 0 until opts.length()) group.addView(RadioButton(this).apply { text = opts.getString(i); id = i })
        next.text = if (idx == questions.length() - 1) "Enviar" else "Proxima"
    }

    private fun onNext() {
        val sel = group.checkedRadioButtonId
        if (sel < 0) { Toast.makeText(this, "Escolha uma opcao", Toast.LENGTH_SHORT).show(); return }
        answers.add(Pair(questions.getJSONObject(idx).getInt("id"), sel))
        idx++
        showQuestion()
    }

    private fun submit() {
        next.isEnabled = false
        prompt.text = "Enviando..."
        val deviceID = SecureConfigManager.getDeviceId() ?: ""
        val arr = JSONArray()
        answers.forEach { (id, ai) -> arr.put(JSONObject().put("id", id).put("answer_index", ai)) }
        val payload = JSONObject().put("device_id", deviceID).put("app_name", appName)
            .put("book", book).put("chapter", chapter).put("answers", arr).put("summary", "")
        Thread {
            try {
                val conn = URL("http://192.168.3.109:8080/api/v1/bible/submit").openConnection() as HttpURLConnection
                conn.requestMethod = "POST"; conn.doOutput = true
                conn.setRequestProperty("Content-Type", "application/json")
                conn.setRequestProperty("X-Device-Token", SecureConfigManager.getDeviceToken() ?: "")
                conn.outputStream.write(payload.toString().toByteArray())
                val j = JSONObject(conn.inputStream.bufferedReader().readText())
                val unlocked = j.optBoolean("unlocked", false)
                runOnUiThread {
                    Toast.makeText(this, if (unlocked) "Desbloqueado!" else "Score insuficiente, tente de novo", Toast.LENGTH_LONG).show()
                    if (unlocked) {
                        packageManager.getLaunchIntentForPackage(appName)?.let { startActivity(it) }
                        finish()
                    } else { idx = 0; answers.clear(); showQuestion(); next.isEnabled = true }
                }
            } catch (e: Exception) {
                runOnUiThread { prompt.text = "Erro no envio: ${e.message}"; next.isEnabled = true }
            }
        }.start()
    }
}
