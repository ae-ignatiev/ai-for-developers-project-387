# Минимальный frontend stack и SPA fallback

Для M0 выбираем declarative React Router, TanStack Query и openapi-fetch
поверх generated OpenAPI types; формы остаются на controlled React state и
`useReducer`. Это разделяет navigation, server state и form state, не требуя
собственного cache слоя или повторного описания API DTO.

## Рассмотренные варианты

- React Router loaders/actions без TanStack Query уменьшили бы число
  зависимостей, но связали бы server state с route transitions. Повторные
  availability requests и invalidation нескольких Owner views после mutations
  проще и явнее выражаются через Query.
- Собственные fetch/cache hooks потребовали бы самостоятельно реализовать
  cancellation, race handling, retries и invalidation.
- React Hook Form, Formik и Zod добавляли бы отдельные state/schema слои для
  небольшого числа форм. Условные поля и Wisher wizard всё равно требуют
  явной доменной логики, а backend остаётся источником истины валидации.
- Hash-based или собственный router не даёт преимуществ для обязательных
  `/owner` и секретных Invitation links. Axios и ручные response DTO заменены
  typed client поверх существующей OpenAPI generation.

## Последствия

- Централизованный `BrowserRouter` содержит nested Owner routes, отдельный
  public Invitation flow и catch-all Not Found. Router loaders/actions и
  route-level lazy loading в M0 не используются.
- Go отдаёт `index.html` только для GET/HEAD non-API route без file extension,
  если static file не найден. Missing assets и `/api/` сохраняют 404. Frontend
  routes и Invitation tokens должны быть URL-safe path segments без extension.
- QueryClient живёт только в памяти. Используются централизованные полные
  query keys, `staleTime: 0`, refetch на mount/focus, cancellation через
  `AbortSignal`, ограниченные GET retries и invalidation после mutations.
  Polling, persisted cache и optimistic updates не используются.
- Создание любой Meeting invalidates весь availability root, поскольку
  Meetings влияют на пересечения всех Invitations. Revoked или missing
  Invitation не может отображаться из stale active cache.
- Единый adapter поверх openapi-fetch возвращает success data и выбрасывает
  `ApiError` со status и generated error payload. Components не обрабатывают
  HTTP error union и не объявляют параллельные response types.
- Query DTO read-only. Form state и одноразовое подтверждение Meeting не
  сохраняются в browser storage и не восстанавливаются после reload.
- Frontend поведение проверяется Vitest, React Testing Library и MSW через
  HTTP boundary; reducers тестируются как pure transitions. Go `httptest`
  проверяет deep links и fallback, а `npm test` входит в `mise run check`.
  Playwright и axe используются в объёме [M0 acceptance matrix](../acceptance/m0.md).

ADR дополняет ADR-0001: embedded SPA, один Go-процесс, отсутствие SSR и
TypeSpec → OpenAPI → TypeScript остаются неизменными. Полная фиксация решения:
[«Минимальный frontend stack M0»](https://github.com/ae-ignatiev/ai-for-developers-project-386/issues/8).
