-- 009: Biblia Unlock (issue #11)
CREATE TABLE IF NOT EXISTS bible_chapters (
    id SERIAL PRIMARY KEY,
    book TEXT NOT NULL,
    chapter INT NOT NULL,
    title TEXT NOT NULL,
    verses JSONB NOT NULL,
    UNIQUE(book, chapter)
);

CREATE TABLE IF NOT EXISTS bible_questions (
    id SERIAL PRIMARY KEY,
    chapter_id INT NOT NULL REFERENCES bible_chapters(id) ON DELETE CASCADE,
    question TEXT NOT NULL,
    options JSONB NOT NULL,
    correct_index INT NOT NULL CHECK (correct_index >= 0)
);

CREATE TABLE IF NOT EXISTS unlock_sessions (
    id SERIAL PRIMARY KEY,
    device_id TEXT NOT NULL,
    app_name TEXT NOT NULL,
    chapter_id INT NOT NULL REFERENCES bible_chapters(id),
    answers JSONB,
    summary TEXT,
    score INT,
    unlocked BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    completed_at TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS unlock_grants (
    id SERIAL PRIMARY KEY,
    device_id TEXT NOT NULL,
    app_name TEXT NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(device_id, app_name)
);

GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA public TO iondomo;
GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA public TO iondomo;

-- Seed: capitulos em dominio publico (Almeida Revista e Corrigida, 1898)
INSERT INTO bible_chapters (book, chapter, title, verses) VALUES
('Salmos', 23, 'O Senhor e o meu pastor',
 '[{"n":1,"t":"O SENHOR e o meu pastor; nada me faltara."},
   {"n":2,"t":"Deitar-me faz em verdes pastos, guia-me mansamente a aguas tranquilas."},
   {"n":3,"t":"Refrigera a minha alma; guia-me pelas veredas da justica por amor do seu nome."},
   {"n":4,"t":"Ainda que eu andasse pelo vale da sombra da morte, nao temeria mal algum, porque tu estas comigo; a tua vara e o teu cajado me consolam."},
   {"n":5,"t":"Preparas uma mesa perante mim na presenca dos meus inimigos, unges a minha cabeça com oleo, o meu calice transborda."},
   {"n":6,"t":"Certamente que a bondade e a misericordia me seguirao todos os dias da minha vida; e habitarei na casa do SENHOR por longos dias."}]'::jsonb),
('Filipenses', 4, 'A paz que excede o entendimento',
 '[{"n":4,"t":"Regozijai-vos sempre no Senhor; outra vez digo: regozijai-vos."},
   {"n":5,"t":"Seja a vossa moderacao conhecida de todos os homens. Perto esta o Senhor."},
   {"n":6,"t":"Nao estejais inquietos por coisa alguma; antes, as vossas peticoes sejam em tudo conhecidas diante de Deus, pela oracao e suplica, com acoes de gracas."},
   {"n":7,"t":"E a paz de Deus, que excede todo o entendimento, guardara os vossos coracoes e os vossos sentimentos em Cristo Jesus."},
   {"n":8,"t":"Quanto ao mais, irmaos, tudo o que e verdadeiro, tudo o que e honesto, tudo o que e justo, tudo o que e puro, tudo o que e amavel, tudo o que e de boa fama, se ha alguma virtude, e se ha algum louvor, nisso pensai."},
   {"n":9,"t":"O que tambem aprendestes, e recebestes, e ouvistes, e vistes em mim, isso fazei; e o Deus de paz estara convosco."}]'::jsonb),
('Joao', 3, 'Deus amou o mundo',
 '[{"n":16,"t":"Porque Deus amou o mundo de tal maneira que deu o seu Filho unigenito, para que todo aquele que nele cre nao perca, mas tenha a vida eterna."},
   {"n":17,"t":"Porque Deus enviou o seu Filho ao mundo nao para que condenasse o mundo, mas para que o mundo fosse salvo por ele."},
   {"n":18,"t":"Quem cre nele nao e condenado; mas quem nao cre ja esta condenado, porquanto nao cre no nome do unigenito Filho de Deus."}]'::jsonb)
ON CONFLICT (book, chapter) DO NOTHING;

INSERT INTO bible_questions (chapter_id, question, options, correct_index)
SELECT id, q, o, c FROM (VALUES
 ((SELECT id FROM bible_chapters WHERE book='Salmos' AND chapter=23),
  'Quem e o pastor do salmista, segundo o salmo?',
  '["O Senhor","O rei de Israel","Um anjo","O proprio salmista"]'::jsonb, 0),
 ((SELECT id FROM bible_chapters WHERE book='Salmos' AND chapter=23),
  'Por que o salmista nao teme andar pelo vale da sombra da morte?',
  '["Porque leva armas","Porque Deus esta com ele","Porque o caminho e facil","Porque vai acompanhado de amigos"]'::jsonb, 1),
 ((SELECT id FROM bible_chapters WHERE book='Salmos' AND chapter=23),
  'Onde o salmista diz que habitara por longos dias?',
  '["No palacio do rei","Na casa do Senhor","Na cidade grande","No templo de ouro"]'::jsonb, 1),
 ((SELECT id FROM bible_chapters WHERE book='Filipenses' AND chapter=4),
  'Qual ordem o apostolo repete no inicio do texto?',
  '["Jejuai sempre","Regozijai-vos sempre no Senhor","Nao faleis","Sai da cidade"]'::jsonb, 1),
 ((SELECT id FROM bible_chapters WHERE book='Filipenses' AND chapter=4),
  'Em vez de ficar inquieto, o que o texto manda fazer?',
  '["Esconder os sentimentos","Resolver tudo sozinho","Tornar as peticoes conhecidas diante de Deus, com acoes de gracas","Preocupar-se mais"]'::jsonb, 2),
 ((SELECT id FROM bible_chapters WHERE book='Filipenses' AND chapter=4),
  'Qual paz guardara os coracoes e sentimentos?',
  '["A paz de Roma","A paz do mundo","A paz do dinheiro","A paz de Deus"]'::jsonb, 3),
 ((SELECT id FROM bible_chapters WHERE book='Joao' AND chapter=3),
  'Por que Deus deu o seu Filho unigenito?',
  '["Para condenar o mundo","Para que todo o que cre nao perca, mas tenha a vida eterna","Para julgar as nacoes","Para mostrar poder"]'::jsonb, 1),
 ((SELECT id FROM bible_chapters WHERE book='Joao' AND chapter=3),
  'Com que proposito Deus enviou o Filho ao mundo?',
  '["Para salvar o mundo","Para destruir o mundo","Para reinar como rei politico","Para punir os pecadores"]'::jsonb, 0),
 ((SELECT id FROM bible_chapters WHERE book='Joao' AND chapter=3),
  'Segundo o versiculo 18, quem nao cre...',
  '["Ja esta condenado","E salvo automaticamente","E esquecido por Deus","Sera julgado depois sem consequencia"]'::jsonb, 0)
) AS t(id, q, o, c)
WHERE NOT EXISTS (SELECT 1 FROM bible_questions);
