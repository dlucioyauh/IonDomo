#!/usr/bin/env python3
"""Gera perguntas biblicas grounded no texto. Dry-run por padrao; --commit grava pending_review.
Provedores OpenAI-compativeis: ollama (local, gratis, ilimitado) | gemini | groq | deepseek."""
import argparse, json, os, re, subprocess, sys, time, urllib.request, urllib.error

PROV = {
 "ollama":   ("http://localhost:11434/v1/chat/completions", "qwen2.5:3b", ""),
 "gemini":   ("https://generativelanguage.googleapis.com/v1beta/openai/chat/completions", "gemini-2.5-flash", "GEMINI_API_KEY"),
 "groq":     ("https://api.groq.com/openai/v1/chat/completions", "llama-3.3-70b-versatile", "GROQ_API_KEY"),
 "deepseek": ("https://api.deepseek.com/v1/chat/completions", "deepseek-flash", "DEEPSEEK_API_KEY"),
}
DSN = None
for l in open("backend-api/.env", encoding="utf-8"):
    if l.startswith("DATABASE_URL="): DSN = l.split("=",1)[1].strip()
if not DSN: sys.exit("DATABASE_URL ausente")

def psql(sql):
    return subprocess.run(["psql",DSN,"-v","ON_ERROR_STOP=1","-q","-t","-A","-c",sql],
                          capture_output=True, text=True, check=True).stdout.strip()

def missing(books, n):
    filt = ""
    if books:
        lst = ",".join("'"+b.strip().lower().replace("'","")+"'" for b in books.split(","))
        filt = f"AND lower(c.book) IN ({lst})"
    return json.loads(psql(f"""SELECT coalesce(json_agg(t),'[]') FROM (
      SELECT c.book,c.chapter,c.verses FROM bible_chapters c
      WHERE NOT EXISTS (SELECT 1 FROM bible_quizzes q
                        WHERE lower(q.book)=lower(c.book) AND q.chapter=c.chapter) {filt}
      ORDER BY CASE lower(c.book) WHEN 'salmos' THEN 1 WHEN 'joao' THEN 2 WHEN 'mateus' THEN 3
        WHEN 'genesis' THEN 4 WHEN 'proverbios' THEN 5 WHEN 'marcos' THEN 6 WHEN 'lucas' THEN 7
        WHEN 'atos' THEN 8 ELSE 99 END, c.book, c.chapter LIMIT {n}) t;"""))


import unicodedata
STOP = set("""a o as os um uma uns umas de do da dos das em no na nos nas por para com que quem qual quais
e ou se ao aos como mais menos muito muita muitos muitas seu sua seus suas ele ela eles elas isso isto
aquele aquela aquilo nao sim ser sao foi era tem ter ha sobre entre ate pelo pela pelos pelas num numa
considera considerado considerada sera serao estao esta diz texto afirma sugere segundo""".split())

def _words(s):
    s = unicodedata.normalize("NFKD", s).encode("ascii","ignore").decode().lower()
    return re.findall(r"[a-z0-9]+", s)

def _content(s):
    return {w for w in _words(s) if len(w) >= 4 and w not in STOP}

def _stems(ws):
    return {(w[:5] if len(w) >= 5 else w) for w in ws}

def _jac(a, b):
    A, B = _stems(_content(a)), _stems(_content(b))
    return len(A & B) / len(A | B) if A | B else 0.0

def grounding(correct, verse_text):
    cw = _stems(_content(correct))
    if not cw: return 0.0
    return len(cw & _stems(_content(verse_text))) / len(cw)

NEG = {"nao","nem","nunca","jamais","ninguem","nada","sem"}

def _has_neg(s):
    return bool(NEG & set(_words(s)))

def _clauses(t):
    cs = [c.strip() for c in re.split(r"[;:.,]", t) if c.strip()]
    return cs or [t]

def best_clause(option, verse):
    ow = _stems(_content(option))
    return max(_clauses(verse), key=lambda c: len(ow & _stems(_content(c))))

def gate(q, verses):
    v = q["verse"]
    vt = verses[v-1]["t"] if 1 <= v <= len(verses) else ""
    correct = q["options"][q["correct_index"]]
    g = grounding(correct, vt)
    o = q["options"]
    dup = max(_jac(o[i], o[j]) for i in range(4) for j in range(i+1, 4))
    bc = best_clause(correct, vt)
    claim = q.get("question", "") + " " + correct
    pol = _has_neg(bc) != _has_neg(claim)
    bad = []
    if g < 0.75: bad.append(f"grounding {g:.2f}")
    if dup >= 0.60: bad.append(f"distratores duplicados {dup:.2f}")
    if pol: bad.append("polaridade invertida")
    info = f"g={g:.2f} dup={dup:.2f} neg={'SIM' if pol else 'nao'}"
    return (not bad), info + (" | " + "; ".join(bad) if bad else "")

SYS = ("Você é um professor de Bíblia que escreve perguntas para crianças de 10 a 14 anos. "
       "Use SOMENTE o texto fornecido; nunca invente fatos nem use conhecimento externo. "
       "Português do Brasil, linguagem simples. Nada de perguntas doutrinárias ou interpretativas.")

def prompt(book, ch, verses, nq):
    txt = "\n".join(f"{v['n']}. {v['t']}" for v in verses)
    return (f"Texto: {book} {ch}\n\n{txt}\n\n"
            f"Crie {nq} perguntas de múltipla escolha sobre fatos deste texto. Cada uma com 4 alternativas, "
            "apenas 1 correta; distratores plausíveis mas claramente errados segundo o texto. "
            "A resposta correta deve usar palavras presentes no versiculo citado. Distratores do mesmo tipo/categoria, plausiveis, sem palavras inventadas e sem serem quase iguais entre si. Nao use 'todas as anteriores' nem 'nenhuma das anteriores'. "
            'Responda APENAS JSON: {"questions":[{"question":"...","options":["","","",""],"correct_index":0,"verse":1}]} '
            "onde verse é o número do versículo que sustenta a resposta.")

def extract(s):
    s = s.strip()
    s = re.sub(r"^```(?:json)?\s*|\s*```$", "", s)
    i, j = s.find("{"), s.rfind("}")
    if i < 0 or j < 0: raise ValueError("sem JSON")
    return json.loads(s[i:j+1])


def call_ollama(model, book, ch, verses, nq):
    txt_prompt = prompt(book, ch, verses, nq)
    need = int(len(txt_prompt)/3) + 1600
    ctx = min(16384, max(4096, need))
    body = {"model": model, "stream": False, "think": False, "format": "json",
            "options": {"temperature": 0.3, "num_ctx": ctx, "num_predict": 1200},
            "messages": [{"role":"system","content":SYS},{"role":"user","content":txt_prompt}]}
    for a in range(3):
        try:
            req = urllib.request.Request("http://localhost:11434/api/chat",
                data=json.dumps(body).encode(), headers={"Content-Type":"application/json"})
            with urllib.request.urlopen(req, timeout=900) as r: d = json.loads(r.read())
            u = {"prompt_tokens": d.get("prompt_eval_count",0), "completion_tokens": d.get("eval_count",0)}
            return extract(d["message"]["content"]).get("questions"), u
        except urllib.error.HTTPError as e:
            det = e.read().decode()[:160]
            if e.code == 400 and "think" in body: body.pop("think"); continue
            if a < 2: time.sleep(4); continue
            print("  HTTP", e.code, det); return None, {}
        except Exception as e:
            if a < 2: time.sleep(4); continue
            print("  erro", type(e).__name__, str(e)[:120]); return None, {}
    return None, {}

def call(url, model, key, book, ch, verses, nq):
    if "11434" in url:
        return call_ollama(model, book, ch, verses, nq)
    body = {"model":model,"messages":[{"role":"system","content":SYS},
            {"role":"user","content":prompt(book,ch,verses,nq)}],
            "temperature":0.3,"max_tokens":1400,"stream":False}
    if key: body["response_format"] = {"type":"json_object"}
    hdr = {"Content-Type":"application/json"}
    if key: hdr["Authorization"] = "Bearer "+key
    for a in range(3):
        try:
            req = urllib.request.Request(url, data=json.dumps(body).encode(), headers=hdr)
            with urllib.request.urlopen(req, timeout=600) as r: d = json.loads(r.read())
            return extract(d["choices"][0]["message"]["content"]).get("questions"), d.get("usage",{})
        except urllib.error.HTTPError as e:
            det = e.read().decode()[:180]
            if e.code == 400 and "response_format" in body: body.pop("response_format"); continue
            if e.code in (429,500,502,503) and a < 2: time.sleep(5*(a+1)); continue
            print("  HTTP", e.code, det); return None, {}
        except Exception as e:
            if a < 2: time.sleep(4*(a+1)); continue
            print("  erro", type(e).__name__, str(e)[:120]); return None, {}
    return None, {}

def screen(qs, verses):
    good = []
    if not isinstance(qs, list): return good
    n = len(verses); seen = set()
    for q in qs:
        if not isinstance(q, dict): continue
        t = q.get("question")
        if not isinstance(t, str) or len(t) < 12 or t in seen: continue
        o = q.get("options")
        if not isinstance(o, list) or len(o) != 4: continue
        if any(not isinstance(x, str) or not x.strip() for x in o) or len(set(o)) != 4: continue
        if q.get("correct_index") not in (0,1,2,3): continue
        v = q.get("verse")
        if not isinstance(v, int) or not (1 <= v <= n): continue
        okg, why = gate(q, verses)
        if not okg:
            print("    reprovada:", t[:58], "|", why); continue
        seen.add(t); good.append(q)
    return good

def esc(s): return "'"+s.replace("'","''")+"'"

def save(book, ch, qs, src):
    vals = [f"({esc(book)},{ch},{esc(q['question'])},"
            f"{esc(json.dumps(q['options'],ensure_ascii=False))}::jsonb,"
            f"{q['correct_index']},'pending_review',{esc(src)},{q['verse']})" for q in qs]
    psql("INSERT INTO bible_quizzes(book,chapter,question,options,correct_index,status,source,source_verse) VALUES "
         + ",".join(vals) + ";")

ap = argparse.ArgumentParser()
ap.add_argument("--provider", default="ollama", choices=list(PROV))
ap.add_argument("--model", default="")
ap.add_argument("--limit", type=int, default=2)
ap.add_argument("--questions", type=int, default=5)
ap.add_argument("--books", default="")
ap.add_argument("--sleep", type=float, default=0.5)
ap.add_argument("--commit", action="store_true")
ap.add_argument("--selftest", action="store_true")
ap.add_argument("--min-questions", type=int, default=3)
a = ap.parse_args()

url, model, envkey = PROV[a.provider]
model = a.model or model
key = os.getenv(envkey, "") if envkey else ""
if envkey and not key: sys.exit(f"defina {envkey}")

if a.selftest:
    vv = json.loads(psql("SELECT verses FROM bible_chapters WHERE book='salmos' AND chapter=1;"))
    BAD = [
      (1,"O que o texto diz sobre quem não segue a lei do SENHOR?","É mal-aventurado",["É bem-aventurado","É ignorante","É ignorado"]),
      (3,"Qual é a característica da árvore do versículo 3?","Dá frutos em todas as estações",["Tem folhas que caem","Dá frutos apenas no verão","Não cresce em regiões úmidas"]),
      (5,"O que o texto afirma sobre os maus?","São como palha que é arrancada pelo vento",["São como árvores que dão frutos","São como árvores que dão frutos todos os dias","São como árvores que não dão frutos"]),
      (2,"O que o texto sugere sobre quem medita na Lei?","É considerado bem-aventurado",["É considerado mau","É considerado ignorante","É considerado ignorado"]),
      (5,"O que o texto afirma sobre os justos no julgamento?","Serão julgados como justos",["Não serão julgados","Serão julgados como maus","Serão julgados como pecadores"]),
    ]
    GOOD = [
      (1,"Segundo o versículo 1, onde o homem bem-aventurado não se senta?","Junto dos escarnecedores",["Junto dos sacerdotes","Junto dos reis","Junto dos profetas"]),
      (3,"Quando a árvore dá fruto, segundo o versículo 3?","A seu devido tempo",["Apenas no verão","Somente no inverno","Uma vez por ano"]),
      (5,"O que acontece com os maus no julgamento?","Não subsistirão",["Serão exaltados","Serão perdoados","Serão coroados"]),
      (6,"O que o SENHOR conhece, segundo o versículo 6?","O caminho dos justos",["O caminho dos reis","O caminho dos sábios","O caminho dos fortes"]),
    ]
    for titulo, data, esperado in [("NEGATIVO: perguntas ruins do 3B", BAD, False),
                                   ("POSITIVO: perguntas corretas escritas a mao", GOOD, True)]:
        print("="*74); print(titulo, "| esperado:", "PASSA" if esperado else "REPROVA"); print("="*74)
        hits = 0
        for v, question, correct, distr in data:
            q = {"verse": v, "question": question, "options": [correct]+distr, "correct_index": 0}
            okg, why = gate(q, vv)
            hits += (okg == esperado)
            print(("PASSA  " if okg else "REPROVA"), f"v{v}", correct[:42], "|", why)
            print("        texto:", vv[v-1]["t"][:150])
        print(f"\n>>> acertos {hits}/{len(data)}\n")
    sys.exit(0)

chs = missing(a.books, a.limit)
print(f"provider={a.provider} model={model} | alvos={len(chs)} | {'COMMIT pending_review' if a.commit else 'DRY-RUN'}")
ok=bad=ti=to=kept=0; t0=time.time()
for c in chs:
    nv = len(c["verses"])
    print(f"\n--- {c['book']} {c['chapter']} ({nv} versiculos) ---", flush=True)
    s = time.time()
    qs, u = call(url, model, key, c["book"], c["chapter"], c["verses"], a.questions)
    el = time.time()-s
    ti += u.get("prompt_tokens",0); to += u.get("completion_tokens",0)
    if not isinstance(qs, list) or not qs:
        print(f"  sem resposta utilizavel ({el:.1f}s)"); bad += 1; time.sleep(a.sleep); continue
    good = screen(qs, c["verses"])
    print(f"  PORTAO: {len(good)}/{len(qs)} aprovadas ({el:.1f}s)")
    for q in good:
        print(f"  [v{q['verse']}] {q['question']}")
        for i,o in enumerate(q["options"]):
            print(f"      {'*' if i==q['correct_index'] else ' '} {o}")
    if len(good) >= a.min_questions:
        if a.commit: save(c["book"], c["chapter"], good, f"{a.provider}:{model}")
        ok += 1; kept += len(good)
    else:
        print(f"  capitulo descartado (menos de {a.min_questions} aprovadas)"); bad += 1
    time.sleep(a.sleep)

el = time.time()-t0
print(f"\ncapitulos ok={ok} descartados={bad} perguntas aprovadas={kept} | tokens in={ti} out={to} | tempo {el:.0f}s")
if ok:
    per = el/ok
    print(f"media {per:.1f}s/capitulo -> 1189 capitulos ~{per*1189/3600:.1f}h")
print("custo: US$ 0.00 (ollama local)" if a.provider=="ollama" else "custo conforme provedor")
