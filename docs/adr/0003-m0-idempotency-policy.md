# Политика идемпотентности M0

M0 выполняет booking mutations в одном Go-процессе, а успешный insert Meeting
является commit даже при последующей потере response. Мы сознательно не
добавляем `Idempotency-Key`, request fingerprints и replay storage для create
Invitation/Meeting: глобальная overlap-проверка уже предотвращает дубликат того
же интервала, а дополнительное idempotency состояние не оправдано минимальным
scope M0.

## Рассмотренные варианты

- `Idempotency-Key` только для Meeting create позволил бы повторно вернуть
  confirmation после потери response. Однако он требует хранения request
  fingerprint и confirmation, правил конфликта ключей и синхронизации replay;
  при этом не даёт общего способа восстановить Meeting или безопасно выбрать
  другой start после неопределённого результата.
- Ключи для всех create operations дали бы единый reliability слой, но добавили
  бы отдельное хранимое состояние и его concurrency semantics ради сценариев,
  которые M0 явно готов принять как ограничение.
- Automatic mutation retries без idempotency keys отклонены: они могут создать
  дубликат Invitation, вернуть stale после PUT или скрыть от Wisher результат
  первой успешной записи.

## Последствия

- GET и HEAD остаются safe operations.
- Full-replacement PUT требует `expectedRevision`. Повтор со старой revision
  возвращает `409 invitation_stale`; Owner сначала получает актуальный detail.
- Revoke естественно идемпотентен: повтор возвращает 200 с текущей revoked
  Invitation без нового revision increment.
- После неопределённого create Invitation response Owner перед повтором
  сверяется со списком. Иначе возможен дубликат Invitation.
- Повтор Meeting create после commit обычно возвращает
  `409 slot_unavailable` и не восстанавливает confirmation. Выбор другого start
  может создать вторую Meeting; Wisher должен обновить availability и осознанно
  решить, повторять ли запись.
- Automatic mutation retries запрещены. Compensating delete и rollback после
  commit не добавляются.

Если эти ограничения перестанут быть приемлемыми, введение idempotency records
потребует нового ADR вместо неявного расширения M0. Исходное решение и полный
wire contract: [«HTTP API, URL и ошибки M0»](https://github.com/ae-ignatiev/ai-for-developers-project-386/issues/2).
