-- Migration 010 (completa): bible cache + quizzes + unlocks + substitutions
CREATE TABLE IF NOT EXISTS bible_chapters_cache (
    book TEXT NOT NULL,
    chapter INT NOT NULL,
    content TEXT NOT NULL,
    fetched_at TIMESTAMPTZ DEFAULT NOW(),
    PRIMARY KEY (book, chapter)
);

CREATE TABLE IF NOT EXISTS bible_quizzes (
    id SERIAL PRIMARY KEY,
    book TEXT NOT NULL,
    chapter INT NOT NULL,
    question TEXT NOT NULL,
    options JSONB NOT NULL,
    correct_index INT NOT NULL CHECK (correct_index BETWEEN 0 AND 3)
);
CREATE INDEX IF NOT EXISTS idx_bible_quizzes_chapter ON bible_quizzes(book, chapter);

-- Tabela de desbloqueios bíblicos (faltava na versão anterior)
CREATE TABLE IF NOT EXISTS bible_unlocks (
    id SERIAL PRIMARY KEY,
    device_id TEXT NOT NULL,
    app_name TEXT NOT NULL,
    bible_book TEXT NOT NULL,
    bible_chapter INT NOT NULL,
    questions JSONB,
    answers JSONB,
    summary TEXT,
    score INT DEFAULT 0,
    unlocked BOOLEAN DEFAULT FALSE,
    completed_at TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_bible_unlocks_device ON bible_unlocks(device_id, completed_at DESC);

-- Seed: 5 capítulos populares (3 perguntas cada)
INSERT INTO bible_quizzes (book, chapter, question, options, correct_index) VALUES
('joao', 3, 'Quem veio falar com Jesus à noite, conforme João 3?',
 '["Nicodemos", "Pedro", "João Batista", "José de Arimateia"]'::jsonb, 0),
('joao', 3, 'Jesus disse que é preciso nascer de novo. De quê?',
 '["Da água e do Espírito", "Do pecado apenas", "Da família", "Do batismo de João"]'::jsonb, 0),
('joao', 3, 'Segundo João 3:16, por que Deus deu seu Filho?',
 '["Para julgar o mundo", "Porque amou o mundo", "Para condenar os ímpios", "Para mostrar poder"]'::jsonb, 1),
('salmos', 23, 'Como Davi descreve o Senhor no início do Salmo 23?',
 '["Meu rei", "Meu pastor", "Meu juiz", "Meu escudo"]'::jsonb, 1),
('salmos', 23, 'Mesmo andando pelo vale da sombra da morte, Davi não teme porque:',
 '["Ele é forte", "Tu estás comigo", "Seus inimigos fugiram", "Ele tem armas"]'::jsonb, 1),
('salmos', 23, 'O que o Senhor prepara para Davi na presença dos seus inimigos?',
 '["Uma mesa", "Uma espada", "Um exército", "Uma fuga"]'::jsonb, 0),
('mateus', 6, 'Como Jesus ensina a começar a oração (Pai Nosso)?',
 '["Deus poderoso", "Pai nosso que estás nos céus", "Senhor dos exércitos", "Ó Deus"]'::jsonb, 1),
('mateus', 6, 'Jesus disse para não andar ansioso. O que ele usa como exemplo?',
 '["Os reis", "Os lírios do campo e as aves", "Os soldados", "Os pescadores"]'::jsonb, 1),
('mateus', 6, 'Segundo Mateus 6:33, o que devemos buscar primeiro?',
 '["Riquezas", "O reino de Deus e sua justiça", "Fama", "Sabedoria"]'::jsonb, 1),
('proverbios', 3, 'Provérbios 3:5 diz para confiar no Senhor de todo o:',
 '["Pensamento", "Coração", "Ser", "Força"]'::jsonb, 1),
('proverbios', 3, 'O que NÃO devemos fazer, segundo Provérbios 3:5?',
 '["Orar", "Confiar", "Nos apoiar em nosso próprio entendimento", "Amar"]'::jsonb, 2),
('proverbios', 3, 'Segundo Provérbios 3:9, com o que devemos honrar o Senhor?',
 '["Nossos bens e as primícias", "Apenas orações", "Sacrifícios de animais", "Jejum"]'::jsonb, 0),
('1 corintios', 13, 'Segundo 1 Coríntios 13, sem o amor, mesmo que eu fale línguas, sou como:',
 '["Um anjo", "Um bronze que soa", "Um profeta", "Um rei"]'::jsonb, 1),
('1 corintios', 13, 'Qual destas NÃO é uma característica do amor, conforme o capítulo?',
 '["É paciente", "É bondoso", "Se irrita facilmente", "Tudo suporta"]'::jsonb, 2),
('1 corintios', 13, 'O que permanece para sempre, segundo 1 Coríntios 13:13?',
 '["Fé, esperança e amor", "Riquezas e saúde", "Sabedoria e força", "Família e amigos"]'::jsonb, 0)
ON CONFLICT DO NOTHING;

GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA public TO iondomo;
GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA public TO iondomo;
