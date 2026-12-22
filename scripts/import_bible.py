#!/usr/bin/env python3
"""Importa a Biblia INTEIRA (capitulos completos) em bible_chapters. Fonte: seven1m/open-bibles (USFX)."""
import argparse, json, os, re, subprocess, sys, urllib.request
import xml.etree.ElementTree as ET

BASE = "https://raw.githubusercontent.com/seven1m/open-bibles/master/"
FILES = {"blivre": "por-blivre.usfx.xml", "arc1911": "por-arc1911.usfx.xml"}

BOOKS = [
 ("GEN","genesis","Gênesis"),("EXO","exodo","Êxodo"),("LEV","levitico","Levítico"),
 ("NUM","numeros","Números"),("DEU","deuteronomio","Deuteronômio"),("JOS","josue","Josué"),
 ("JDG","juizes","Juízes"),("RUT","rute","Rute"),("1SA","1 samuel","1 Samuel"),("2SA","2 samuel","2 Samuel"),
 ("1KI","1 reis","1 Reis"),("2KI","2 reis","2 Reis"),("1CH","1 cronicas","1 Crônicas"),("2CH","2 cronicas","2 Crônicas"),
 ("EZR","esdras","Esdras"),("NEH","neemias","Neemias"),("EST","ester","Ester"),("JOB","jo","Jó"),
 ("PSA","salmos","Salmos"),("PRO","proverbios","Provérbios"),("ECC","eclesiastes","Eclesiastes"),
 ("SNG","cantares","Cantares"),("ISA","isaias","Isaías"),("JER","jeremias","Jeremias"),
 ("LAM","lamentacoes","Lamentações"),("EZK","ezequiel","Ezequiel"),("DAN","daniel","Daniel"),
 ("HOS","oseias","Oséias"),("JOL","joel","Joel"),("AMO","amos","Amós"),("OBA","obadias","Obadias"),
 ("JON","jonas","Jonas"),("MIC","miqueias","Miquéias"),("NAM","naum","Naum"),("HAB","habacuque","Habacuque"),
 ("ZEP","sofonias","Sofonias"),("HAG","ageu","Ageu"),("ZEC","zacarias","Zacarias"),("MAL","malaquias","Malaquias"),
 ("MAT","mateus","Mateus"),("MRK","marcos","Marcos"),("LUK","lucas","Lucas"),("JHN","joao","João"),
 ("ACT","atos","Atos"),("ROM","romanos","Romanos"),("1CO","1 corintios","1 Coríntios"),("2CO","2 corintios","2 Coríntios"),
 ("GAL","galatas","Gálatas"),("EPH","efesios","Efésios"),("PHP","filipenses","Filipenses"),("COL","colossenses","Colossenses"),
 ("1TH","1 tessalonicenses","1 Tessalonicenses"),("2TH","2 tessalonicenses","2 Tessalonicenses"),
 ("1TI","1 timoteo","1 Timóteo"),("2TI","2 timoteo","2 Timóteo"),("TIT","tito","Tito"),("PHM","filemom","Filemom"),
 ("HEB","hebreus","Hebreus"),("JAS","tiago","Tiago"),("1PE","1 pedro","1 Pedro"),("2PE","2 pedro","2 Pedro"),
 ("1JN","1 joao","1 João"),("2JN","2 joao","2 João"),("3JN","3 joao","3 João"),("JUD","judas","Judas"),
 ("REV","apocalipse","Apocalipse"),
]
ALIAS = {"JOH":"JHN","EZE":"EZK","SOS":"SNG","NAH":"NAM","JOE":"JOL","PHLM":"PHM","MT":"MAT","MK":"MRK",
         "LK":"LUK","JAM":"JAS","APC":"REV","1PT":"1PE","2PT":"2PE","PS":"PSA","PR":"PRO","EC":"ECC"}
BY_CODE = {c:(s,d) for c,s,d in BOOKS}
SKIP = {"f","ft","x","s","h","id","table","figure","fr","fk","fq"}
CHECK = {("joao",3):36,("salmos",23):6,("filipenses",4):23,("1 corintios",13):13,("mateus",6):34,("proverbios",3):35,("genesis",1):31}

def parse(xml_text):
    root = ET.fromstring(xml_text)
    st = {"b":None,"c":None,"v":None,"buf":[]}
    out = {}
    def flush():
        if st["b"] and st["c"] is not None and st["v"] is not None:
            t = re.sub(r"\s+"," ","".join(st["buf"])).strip()
            if t: out.setdefault((st["b"],st["c"]),{})[st["v"]] = t
        st["v"]=None; st["buf"]=[]
    def add(t):
        if t and st["v"] is not None: st["buf"].append(t)
    def rec(el):
        tag = el.tag
        if tag=="book": st["b"]=el.get("id") or el.get("n")
        elif tag=="c":
            flush(); n=el.get("id") or el.get("n")
            if n and n.isdigit(): st["c"]=int(n)
            add(el.tail); return
        elif tag=="v":
            flush(); n=el.get("id") or el.get("n")
            if n and n.isdigit(): st["v"]=int(n)
            add(el.tail); return
        elif tag=="ve": flush(); add(el.tail); return
        elif tag in SKIP: add(el.tail); return
        add(el.text)
        for ch in el: rec(ch)
        add(el.tail)
    for b in root.findall("book"):
        flush(); rec(b)
    flush()
    return out

def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--version", default="blivre", choices=list(FILES))
    ap.add_argument("--load", action="store_true")
    a = ap.parse_args()

    path = "/tmp/"+FILES[a.version]
    if not os.path.exists(path):
        print("baixando", BASE+FILES[a.version]); sys.stdout.flush()
        with urllib.request.urlopen(BASE+FILES[a.version], timeout=180) as f, open(path,"wb") as o:
            o.write(f.read())
    print("arquivo:", os.path.getsize(path), "bytes")

    raw = parse(open(path, encoding="utf-8").read())
    rows, unmapped = [], set()
    for (code, ch), verses in raw.items():
        code = ALIAS.get(code, code)
        if code not in BY_CODE: unmapped.add(code); continue
        slug, disp = BY_CODE[code]
        vs = [{"n":n,"t":verses[n]} for n in sorted(verses)]
        rows.append((slug, ch, f"{disp} {ch}", json.dumps(vs, ensure_ascii=False)))

    books = {r[0] for r in rows}
    print(f"livros: {len(books)} | capitulos: {len(rows)} | versiculos: {sum(len(json.loads(r[3])) for r in rows)}")
    if unmapped: print("codigos ignorados:", sorted(unmapped))

    idx = {(r[0], r[1]): len(json.loads(r[3])) for r in rows}
    fails = [(k, idx.get(k), v) for k, v in CHECK.items() if idx.get(k) != v]
    for (slug, ch), want in CHECK.items():
        print(f"  check {slug} {ch}: {idx.get((slug,ch))} (esperado {want})")
    if len(books) != 66 or len(rows) < 1180 or fails:
        print("VALIDACAO FALHOU — nada foi gravado:", fails); sys.exit(2)
    print("validacao OK")

    if not a.load:
        print("\nDRY-RUN. Amostra joao 3:16 ->")
        for r in rows:
            if r[0]=="joao" and r[1]==3:
                print(json.loads(r[3])[15]["t"][:200])
        print("\npra gravar: python3 scripts/import_bible.py --version", a.version, "--load")
        return

    dsn = None
    for line in open("backend-api/.env", encoding="utf-8"):
        if line.startswith("DATABASE_URL="): dsn = line.split("=",1)[1].strip()
    if not dsn: print("DATABASE_URL nao encontrada"); sys.exit(3)

    def q(s): return "'"+s.replace("'","''")+"'"
    sql = ["BEGIN;",
           "UPDATE bible_chapters c SET book=lower(c.book) WHERE c.book<>lower(c.book) AND NOT EXISTS (SELECT 1 FROM bible_chapters d WHERE d.book=lower(c.book) AND d.chapter=c.chapter);"]
    for i in range(0, len(rows), 40):
        chunk = rows[i:i+40]
        vals = ",".join(f"({q(s)},{c},{q(t)},{q(j)}::jsonb)" for s,c,t,j in chunk)
        sql.append("INSERT INTO bible_chapters(book,chapter,title,verses) VALUES "+vals+
                   " ON CONFLICT (book,chapter) DO UPDATE SET verses=EXCLUDED.verses;")
    sql += ["DELETE FROM bible_chapters_cache;", "COMMIT;"]
    open("/tmp/bible_full.sql","w",encoding="utf-8").write("\n".join(sql))
    print("SQL gerado:", os.path.getsize("/tmp/bible_full.sql"), "bytes")
    subprocess.run(["psql", dsn, "-v","ON_ERROR_STOP=1","-f","/tmp/bible_full.sql"], check=True)
    print("IMPORTADO")

main()
