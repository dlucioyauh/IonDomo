#!/bin/bash
cd /home/dlucioyauh/projetos/IonDomo

echo "=== Progresso de Perguntas Bíblicas ==="
PGPASSWORD=iondomo123 psql -U iondomo -d iondomo_db -h localhost -c "
SELECT 
  (SELECT count(*) FROM bible_chapters) as total_capitulos,
  (SELECT count(DISTINCT (book, chapter)) FROM bible_quizzes) as com_perguntas,
  ROUND(100.0 * (SELECT count(DISTINCT (book, chapter)) FROM bible_quizzes) / (SELECT count(*) FROM bible_chapters), 1) as percentual;
"

echo ""
echo "=== Exemplos de perguntas geradas ==="
PGPASSWORD=iondomo123 psql -U iondomo -d iondomo_db -h localhost -c "
SELECT book, chapter, question
FROM bible_quizzes
ORDER BY RANDOM()
LIMIT 3;
"
