# Licenças de conteúdo — IonDomo

## Texto bíblico: Bíblia Livre (BLIVRE, 2018)
- **Autores:** Diego Santos, Mario Sérgio e Marco Teles — Projeto Bíblia Livre
- **Origem:** export USFX do eBible.org, edição Textus Receptus de fevereiro/2018
- **Fonte do arquivo:** https://github.com/seven1m/open-bibles (`por-blivre.usfx.xml`)
- **Licença:** CC BY 3.0 BR — https://creativecommons.org/licenses/by/3.0/br/
  (o pacote eBible.org também carrega aviso CC BY 4.0; atendemos ambos)
- **Uso comercial:** permitido, mediante atribuição.
- **Modificações feitas pelo IonDomo:** remoção de notas de rodapé e de títulos de seção;
  normalização de espaços; nomes de livros em slug minúsculo sem acento.
- **Onde o crédito aparece:** resposta de `GET /api/v1/bible/chapter/:book/:chapter`
  (campos `translation`, `license`, `license_url`, `attribution`) e rodapé da tela `/bible`.
- **Pendente:** exibir o mesmo crédito no app Android (`BibleUnlockActivity`).

## Alternativa sem obrigação de crédito
Almeida Revista e Corrigida, Lisboa 1911 (`por-arc1911.usfx.xml`) — **domínio público**.
Contrapartida: ortografia de 1911 ("creou", "ceu", "abysmo"), pior para leitura infantil.

## NÃO USAR em produto comercial
`thiagobodruk/biblia` (`aa.json`, `acf.json`, `nvi.json`): repositório CC BY-**NC** e
textos de propriedade de SBB / SBTB / Biblica. Incompatível com SaaS pago.

## Perguntas (quizzes)
Autoria própria do IonDomo. Não derivam do texto licenciado além da referência factual.
