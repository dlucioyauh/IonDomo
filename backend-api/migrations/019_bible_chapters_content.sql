INSERT INTO bible_chapters (book, chapter, title, verses) VALUES
('1 Corintios', 13, 'O hino do amor', $j$[
 {"n":1,"t":"Ainda que eu falasse as linguas dos homens e dos anjos, e nao tivesse amor, seria como o metal que soa ou como o sino que tine."},
 {"n":2,"t":"E ainda que tivesse o dom de profecia, e conhecesse todos os misterios e toda a ciencia, e ainda que tivesse toda a fe, de maneira tal que transportasse os montes, e nao tivesse amor, nada seria."},
 {"n":3,"t":"E ainda que distribuisse toda a minha fortuna para sustento dos pobres, e ainda que entregasse o meu corpo para ser queimado, e nao tivesse amor, nada disso me aproveitaria."},
 {"n":4,"t":"O amor e sofredor, e benigno; o amor nao e invejoso; o amor nao trata com leviandade, nao se ensoberbece."},
 {"n":5,"t":"Nao se porta com indecencia, nao busca os seus interesses, nao se irrita, nao suspeita mal;"},
 {"n":6,"t":"Nao folga com a injustica, mas folga com a verdade;"},
 {"n":7,"t":"Tudo sofre, tudo cre, tudo espera, tudo suporta."},
 {"n":8,"t":"O amor nunca falha; mas havendo profecias, serao aniquiladas; havendo linguas, cessarao; havendo ciencia, desaparecera;"},
 {"n":9,"t":"Porque, em parte, conhecemos, e em parte profetizamos;"},
 {"n":10,"t":"Mas, quando vier o que e perfeito, entao o que o e em parte sera aniquilado."},
 {"n":11,"t":"Quando eu era menino, falava como menino, sentia como menino, discorria como menino, mas, logo que cheguei a ser homem, acabei com as coisas de menino."},
 {"n":12,"t":"Porque agora vemos por espelho em enigma, mas entao veremos face a face; agora conheco em parte, mas entao conhecerei como tambem sou conhecido."},
 {"n":13,"t":"Agora, pois, permanecem a fe, a esperanca e o amor, estes tres, mas o maior destes e o amor."}
]$j$::jsonb)
ON CONFLICT (book, chapter) DO NOTHING;
