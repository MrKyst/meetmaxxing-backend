# MeeetMaxxing — MVP планировщика встреч

## Запуск
1. Установите Docker и Docker Compose.
2. Соберите фронтенд: `cd frontend && npm install && npm run build && cd ..` //TODO
3. Запустите: `docker compose up --build`
4. Откройте `http://localhost`.

API: `http://localhost/api/v1`; health check: `/health`.

## Реализовано
- Регистрация и вход по email/паролю (bcrypt + JWT).
- Создание встреч двух типов: `bounded` (слоты задаются организатором) и `free` (слоты появятся после расширения UI/API).
- Режим принятия решения: `organizer` или `automatic` (автоматический выбор требует отдельного фонового процесса/правила закрытия голосования; сейчас хранится настройка).
- Участники, слоты и голоса в схеме БД.
- Создание/просмотр/изменение/удаление встреч; голосование и финализация через API.
- React UI для регистрации, входа и создания/просмотра встреч; Nginx reverse proxy.

## Основные API
- `POST /api/v1/auth/register` `{ "email", "display_name", "password" }`
- `POST /api/v1/auth/login` `{ "email", "password" }`
- `GET /api/v1/me`
- `POST /api/v1/meetings` `{ "title", "description", "mode":"bounded|free", "decision_mode":"organizer|automatic", "deadline":null, "slots":[{"starts_at":"RFC3339","ends_at":"RFC3339","priority":0}] }`
- `GET /api/v1/meetings`
- `GET /api/v1/meetings/{id}`
- `PATCH /api/v1/meetings/{id}` `{ "title", "description", "deadline":null }`
- `DELETE /api/v1/meetings/{id}`
- `POST /api/v1/meetings/{id}/votes` `{ "slot_id", "availability":"yes|maybe|no", "comment":"" }`
- `POST /api/v1/meetings/{id}/finalize` `{ "slot_id" }`

Все endpoints, кроме регистрации, входа и health, требуют `Authorization: Bearer <JWT>`.

## Важные следующие этапы
- Приглашения по ссылке и участники без аккаунта (токены приглашений с ограниченными правами).
- Добавление/удаление участников и роли organizer/admin/participant.
- Генерация временных слотов для свободных встреч и несколько слотов в bounded-встрече.
- Алгоритм ранжирования: `yes` > `maybe` > `no`, приоритеты участника и tie-break по предпочтениям организатора.
- Автоматическое закрытие по дедлайну (worker/cron), Telegram bot и Mini App, ICS export, WebSocket уведомления.
- Rate limiting, email verification, password reset, refresh-token rotation, audit log.
- Для production: TLS, секреты из secret manager, ограничение CORS, миграции отдельным job, structured logging, тесты и мониторинг.

## Примечание
Это стартовый MVP-каркас, а не production-ready релиз. Перед публичным запуском нужно добавить перечисленные меры безопасности и тесты.
