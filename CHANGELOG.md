## v0.8.0 — Auth de produção + purga de histórico
- JWT (pai) + X-Device-Token (device) + pareamento por código curto E2E no Poco M5
- DEVICE_LEGACY_AUTH e legacyDeviceAllowed removidos: produção exige credencial sempre
- /device/rules devolve rules + blocked_apps; overlay autenticado
- Purga de history: cookies.txt e binário server removidos de todos os commits
- Dívida registrada: setup-java v5 / Node (#70), majors Android (#61)

# Changelog - IonDomo

Todas as mudanças notáveis neste projeto serão documentadas neste arquivo.

O formato é baseado em [Keep a Changelog](https://keepachangelog.com/pt-BR/1.0.0/),
e este projeto adere ao [Semantic Versioning](https://semver.org/lang/pt-BR/).

## [0.4.5] - 2026-11-22

### 🏷️ Nomes reais dos apps + filtro de system completo
- ✅ Android: `getApplicationLabel()` (PayPal, Santo Amaro, WhatsApp, VPN-Vrrh)
- ✅ Android: `FLAG_UPDATED_SYSTEM_APP` (Account/Google/Photos/Dialer agora filtrados)
- ✅ Backend: coluna `label` em app_catalog + JOIN no dashboard
- ✅ Frontend: `resolveAppName()` com prioridade label > catálogo > heurística
- 🚧 Issue #17 registrada

---

## [0.4.5] - 2026-11-22

### 🏗️ Fix de design: ícones só de apps USADOS (441 -> ~20)
- ✅ AppIconCollector v5: cruza UsageStats (24h) x PackageManager, filtra FLAG_SYSTEM
- ✅ Payload ~60KB (antes ~3MB), BodyLimit 5M, errorStream corrigido
- ✅ Filtro de system automático (só apps não-system usados entram no catálogo)
- 🚧 Issue #17 registrada
- 💡 LGPD: minimização real (não coletar ícone de 441 pacotes)

---

## [0.4.4] - 2026-11-22

### 🐛 Fix raiz: NetworkOnMainThreadException (thread)
- ✅ AppIconCollector: envio movido para background Thread (causa real do catálogo vazio)
- ✅ Logging `IonDomo_Catalog` (apps/system/icon/bytes/response)
- ✅ Reset flag v3 + outputStream.use
- 🚧 Issue #16 registrada
- 💡 Lição: e.printStackTrace() engolia erro -> Log.e com tag

---

## [0.4.3] - 2026-11-22

### 🐛 Fix crítico: Package Visibility (Android 11+)
- ✅ `QUERY_ALL_PACKAGES` adicionada (causa raiz: só 2 apps visíveis)
- ✅ Reset flag catálogo (v2) + timeout 30s + BodyLimit 2M
- 🚧 Issue #15 registrada
- 💡 Insight: Vrrh=VPN (risco #14), Account/Packageinstaller=system

---

## [0.4.2] - 2026-11-22

### 🖼️ Ícones reais + filtro preciso (v0.4.2)
- ✅ Android: `AppIconCollector` extrai ícone real via PackageManager (base64, 72x72)
- ✅ Android: flag `FLAG_SYSTEM` real (não heurística de string)
- ✅ Backend: endpoint `POST /api/v1/app-catalog` (ícone = metadado, enviado 1x)
- ✅ Backend: dashboard JOIN com app_catalog + filtro por is_system real
- ✅ Frontend: renderiza `data:image/png;base64` + fallback elegante
- 🚧 Issue #13 (ícones reais) e #14 (detecção de apps de risco: VPN/mods)

### 💡 Insight de produto
Vrrh (VPN) e W4b (WhatsApp mod) detectados → viram ALERTA de risco para pais (issue #14)

---

## [0.4.1] - 2026-11-22

### 🎨 UX: Filtrar apps de sistema + Ícones reais
- ✅ Backend: query com NOT LIKE para pacotes MIUI/Android/Google internos
- ✅ Frontend: `isSystemApp()` como filtro duplo (defesa em profundidade)
- ✅ Catálogo `appCatalog.ts` com ícones do Google Play (Instagram, WhatsApp, YouTube, TikTok, ChatGPT, Discord, Roblox, Minecraft, Netflix, Spotify, etc.)
- ✅ Fallback elegante com inicial colorida + cor determinística
- ✅ Barra de busca por nome de app
- ✅ LGPD: minimização de dados (apps de sistema removidos)

### 🎮 Roadmap de Gamificação (Issues #7-#11)
- #7 XP + ranking mundial anonimizado
- #8 9 Coros Angelicais (patentes)
- #9 Classes de Personagens Bíblicos
- #10 Desafios de Treino Físico (LGPD Art.11)
- #11 Bíblia Unlock (motor de conteúdo + quiz)

---

## [0.4.0] - 2026-11-22

### 🎮 Nova Visão: Discipulado Gamificado
- ✅ Migration v0.4: tabelas `app_usage`, `parental_controls`, `bible_unlocks`, `devices`
- ✅ Backend: coleta de TODOS os apps (batch) + endpoints de controle parental
- ✅ Dashboard 3D gamificado (padrão Ionkod Premium) com toggles de bloqueio/limite
- 🚧 Issues #7-#11 criadas: ranking XP, coros angelicais, classes bíblicas, desafios físicos, Bíblia Unlock
- 🔧 Fix: removido import 'encoding/json' não usado (crash do backend)

### 🎯 Reposicionamento do Produto
IonDomo evolui de 'controle parental passivo' para 'plataforma de discipulado gamificado com controle parental ativo'.

---

## [0.3.0] - 2026-11-22

### 🎨 Dashboard Web (Marco 2 Concluído)
- ✅ Next.js 16.4.6 com App Router + Turbopack
- ✅ Gráfico de barras (Recharts) com dados reais de telemetria
- ✅ Endpoint `GET /api/v1/dashboard` no backend Go
- ✅ Query SQL agregada: `SUM(duration_seconds) GROUP BY app_name`
- ✅ Cards de resumo: Dispositivo, Apps Monitorados, Status
- ✅ Testado end-to-end: Poco M5 → Go → TimescaleDB → Browser
- ✅ Dados reais: Instagram 4h26m, WhatsApp 20min

### 🔧 Backend Go (v0.3.0)
- ✅ `pgxpool` para pool de conexões PostgreSQL
- ✅ Handler `handleGetDashboard` com query otimizada
- ✅ Logging estruturado com contagem de apps
- ✅ Latência média: 7.9ms

### 📊 Métricas Atualizadas
- Commits: 15+
- Endpoints API: 3 (health, telemetry, dashboard)
- Camadas funcionais: 6 (coleta, transporte, API, DB, UI, CI/CD)
- Dispositivos reais testados: Poco M5 (Android 14, MIUI)

---

## [0.1.0] - 2026-11-22

### 🎉 Conquistas Épicas

#### CI/CD & Segurança Enterprise
- ✅ Pipeline GitHub Actions completo com `gitleaks` para detecção de secrets
- ✅ Branch protection rules com required status checks
- ✅ Code owners configurado para revisão obrigatória
- ✅ Admin bypass configurado para fundador (dlucioyauh)
- ✅ Security audit script com 12 pontos de conformidade LGPD
- ✅ Zero secrets hardcoded no repositório (gitleaks clean)

#### Backend Go (API REST)
- ✅ Servidor HTTP com Echo framework
- ✅ Rate limiting configurado (100 req/min por IP)
- ✅ Logging estruturado com zerolog
- ✅ Graceful shutdown (SIGTERM/SIGINT)
- ✅ Middleware de tracing (X-Request-Id)
- ✅ Health check endpoint (`/health`)
- ✅ Telemetry endpoint (`POST /api/v1/telemetry`) - Status 202 Accepted
- ✅ CORS configurado para desenvolvimento local

#### Agente Android (Kotlin)
- ✅ App compila com Gradle 8.2 + JDK 17
- ✅ MainActivity funcional com teste de conectividade
- ✅ Network security config para HTTP local (cleartext)
- ✅ Permissões: INTERNET + PACKAGE_USAGE_STATS
- ✅ Teste de integração bem-sucedido: Poco M5 → Backend Go
- ✅ Latência: 3.5ms (Wi-Fi local)

#### Infraestrutura & DevOps
- ✅ KVM habilitado no Arch Linux para emulação Android
- ✅ ADB configurado para dispositivos físicos (Poco M5)
- ✅ Bypass de restrições MIUI (instalação manual via APK)
- ✅ Sentry removido do build (causava crash por DSN faltante)

### 🔧 Correções Críticas
- Fix: Removido plugin Sentry (causava `IllegalArgumentException: DSN is required`)
- Fix: Corrigido `grep -rnwE` no workflow (sintaxe quebrada)
- Fix: Alinhado nome do status check com branch protection rule
- Fix: Adicionado admin bypass para permitir merge solo

### 📊 Métricas
- Commits: 12+
- Pull Requests: 17 (1 merged)
- Checks CI/CD: 2 (Android Build + Security Audit) - ambos verdes
- Dispositivos testados: Poco M5 (Android 14, MIUI)
- Backend: Go 1.21+ rodando em Arch Linux

---

## [0.0.1] - 2026-11-21

### 🚀 Fundação do Projeto
- Initial secure project structure
- GitHub Actions security audit workflow
- Go backend com rate limiting e Open Graph
- Android Manifest e Gradle config com Sentry
- Pre-compilation infrastructure via Python
- Clean README.md (post-history-cleanup)
