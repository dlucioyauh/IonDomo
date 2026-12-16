# IonForge — Mapa do Sistema (UML)
```mermaid
classDiagram
  class User { uuid id; string email; string nickname; int idade; float peso; float altura }
  class Attribute { int id; string key; string label; string created_by }
  class UserAttribute { uuid user_id; int attribute_id; int xp; int level }
  class PointsLedger { bigint id; uuid user_id; int delta; string reason; string source }
  class Quest { int id; string key; string kind; int xp_reward; float weight }
  class QuestCompletion { uuid user_id; int quest_id; bool verified }
  class Title { uuid user_id; string title; string attribute_key; int season }
  class Leaderboard { uuid user_id; bigint score }
  User "1" --> "*" UserAttribute
  Attribute "1" --> "*" UserAttribute
  User "1" --> "*" PointsLedger
  User "1" --> "*" QuestCompletion
  Quest "1" --> "*" QuestCompletion
  User "1" --> "*" Title
  PointsLedger --> Leaderboard : aggregate
```
