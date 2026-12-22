# M0 acceptance evidence

Evidence for [spec #10](https://github.com/ae-ignatiev/ai-for-developers-project-386/issues/10)
and [issue #21](https://github.com/ae-ignatiev/ai-for-developers-project-386/issues/21).
The [acceptance matrix](m0.md) owns the expected results and test levels.
[`mise run check`](../../mise.toml) invokes every command below through
[`hk.pkl`](../../hk.pkl); [the quality workflow](../../.github/workflows/quality.yml)
and the pre-push hook run the same gate.

## Domain, Store, configuration and process — `go test -race ./...`

In the table, `domain/`, `memory/`, `config/` and `httpserver/` are Go packages
under [`internal/`](../../internal). `main` is [`cmd/registratura`](../../cmd/registratura).

| ID | Executable evidence |
| --- | --- |
| DOM-001 | `domain.TestAvailabilityGridAndOfferedDuration`, `memory.TestGetPublicAvailabilityValidatesDurationAndDate`, `httpserver.TestOfflineMeetingCreateErrorsHTTP` (off-grid create) |
| DOM-002 | `domain.TestAvailabilityBookingWindowBoundaries`, `memory.TestBookingRechecksClockAndWindowAtCreate` |
| DOM-003 | `domain.TestAvailabilityBookingWindowBoundaries` (configured local window) |
| DOM-004 | `domain.TestAvailabilityCurrentTime`, `memory.TestGetPublicAvailabilityUsesExactlyOneClockRead`, `memory.TestBookingRechecksClockAndWindowAtCreate` |
| DOM-005 | `domain.TestAvailabilityDefaultWorkingSchedule` |
| DOM-006 | `domain.TestAvailabilityContinuousWorkingCoverage` |
| DOM-007 | `domain.TestAvailabilityStopSlots`, `memory.TestGetPublicAvailabilityHonoursStopSlotsFromConfig` |
| DOM-008 | `domain.TestAvailabilityBusyMeetingsExposeOnlyFreeStarts`, `memory.TestConcurrentMeetings` (partial overlap across formats), `httpserver.TestOfflineMeetingCommitsEvenIfResponseIsLostAndDoesNotReplay` |
| DOM-009 | `memory.TestConcurrentMeetings/touching` |
| DOM-010 | `memory.TestMeetingCreateRacesWithInvitationEditAndRevoke`, `memory.TestRevokedInvitationHistoryKeepsPastAndFutureMeetings` |
| DOM-011 | `domain.TestAvailabilityReturnsNoStartsWhenOfferedDurationExceedsWindow`, `httpserver.TestPublicAvailabilityHTTPReturnsFreeOwnerZoneStarts` |
| DOM-012 | `domain.TestAvailabilitySpringForwardSkipsNonexistentStarts` |
| DOM-013 | `domain.TestAvailabilityAutumnRepetitionKeepsBothOccurrences`, `httpserver.TestAvailabilityContractPreservesRepeatedOffsets` |
| DOM-014 | `domain.TestAvailabilityMidnightBoundariesAndDayStart` |
| DOM-015 | `httpserver.TestOfflineMeetingCommitsEvenIfResponseIsLostAndDoesNotReplay` (reads available start, commits, verifies conflict and single stored snapshot) |
| DOM-016 | `memory.TestConcurrentMeetings/same_start` |
| DOM-017 | `memory.TestConcurrentMeetings` (partial overlap and touching subtests) |
| DOM-018 | `memory.TestConcurrentMeetings`, `memory.TestMeetingCreateRacesWithInvitationEditAndRevoke` (barriers, no predetermined winner) |
| STORE-001 | `memory.TestNewStoreStartsWithoutPreviousInvitationsTokensOrMeetings` |
| STORE-002 | `memory.TestStoreDetachesValuesAtEveryBoundary`, `memory.TestStoreUpdateInvitationDetachesValuesAndKeepsTokenIndex`, `memory.TestRevokedInvitationHistoryKeepsPastAndFutureMeetings` |
| STORE-003 | `memory.TestDefaultIDAndTokenEncoding`, `memory.TestCollisionsRetryUpToEightAttempts`, `memory.TestTokenCollisionRetainsOriginalMapping` |
| STORE-004 | `memory.TestCollisionExhaustionAndEntropyFailureDoNotWrite`, `httpserver.TestInternalErrorResponses`, `httpserver.TestOfflineMeetingIDFailureDoesNotCommit` |
| STORE-005 | `memory.TestCreateInvitationIdentityAndTimestamps`, `memory.TestStoreUpdateInvitationFullReplacementAndNoOp`, `memory.TestOwnerScheduleReadsClockOncePerSnapshot`, `memory.TestGetPublicAvailabilityUsesExactlyOneClockRead` |
| CONF-001 | `config.TestLoadSource`, `config.TestDefaultsAndOverrides`, `domain.TestAvailabilityDefaultWorkingSchedule` |
| CONF-002 | `config.TestDefaultsAndOverrides`, `memory.TestEmptyWorkingWeekDisablesAvailability` |
| CONF-003 | `config.TestLoadSource`, `config.TestInvalidConfig`, `main.TestInvalidConfigStopsProcessBeforeListen` |
| CONF-004 | `config.TestInvalidConfig`, `config.TestTouchingWorkAndOverlappingStops` |
| CONF-005 | `memory.TestNewStoreStartsWithoutPreviousInvitationsTokensOrMeetings`; also [`scripts/restart-smoke.mjs`](../../scripts/restart-smoke.mjs) via `bash scripts/docker-smoke.sh` |

## Invitation and Meeting model — Go race tests, `npm test` and `npm run test:e2e`

Frontend sources in this table are under [`web/src/`](../../web/src); browser
specs are under [`web/e2e/`](../../web/e2e).

| ID | Executable evidence |
| --- | --- |
| MODEL-001 | `memory.TestCreateInvitationIdentityAndTimestamps`, `memory.TestStoreUpdateInvitationFullReplacementAndNoOp` |
| MODEL-002 | `domain.TestValidateCreateInvitationFieldRules`; `invitations.test.tsx` maps field errors, `form.test.ts` exercises canonical payloads and duration rows |
| MODEL-003 | `domain.TestValidateUpdateInvitationValidatesEveryReplacementField`, `memory.TestStoreUpdateInvitationFullReplacementAndNoOp`, `memory.TestOnlineMeetingKeepsBothPhoneSnapshotsAfterInvitationEdit`; `invitations.test.tsx` clears disabled format fields in create and edit |
| MODEL-004 | `domain.TestValidateCreateInvitationNormalizesValidInput`, `domain.TestValidateCreateInvitationFieldRules`, `memory.TestOfflineMeetingRequiresFinalLocationWithinConfiguredLimit`, `httpserver.TestValidationEnvelopeHTTP`, `httpserver.TestMeetingFormatValidationHTTP`; `invitations.test.tsx` and `meeting.test.tsx` verify field feedback |
| MODEL-005 | `memory.TestGetPublicAvailabilityReflectsEditedDurations`, `httpserver.TestInvitationWithNoFittingDurationContract`; `wizard.test.tsx` verifies successful empty availability |
| MODEL-006 | `memory.TestOfflineMeetingKeepsFinalLocationAfterInvitationEdit`, `memory.TestOfflineMeetingRequiresFinalLocationWithinConfiguredLimit`; `offline-meeting.spec.ts` verifies the final location and one-time confirmation after edit |
| MODEL-007 | `memory.TestOnlineMeetingKeepsBothPhoneSnapshotsAfterInvitationEdit`; `online-meeting.spec.ts` verifies guidance and phone snapshots in confirmation and Calendar |
| MODEL-008 | `memory.TestConcurrentMeetings` (cross-format competitors), `httpserver.TestMeetingFormatValidationHTTP`, `httpserver.TestMeetingConfirmationHTTP`; `meeting.test.tsx` posts only the selected variant |
| MODEL-009 | `memory.TestStoreUpdateInvitationFullReplacementAndNoOp`, `memory.TestStoreUpdateInvitationRejectsWithoutChangingState`, `httpserver.TestUpdateInvitationHTTP`, `httpserver.TestUpdateInvitationStaleRevisionChangesNothing`, `httpserver.TestInvitationHistoryHTTP` |
| MODEL-010 | `memory.TestPublicInvitationWindowAndRevokedLookup`, `httpserver.TestRevokeInvitationHTTP`, `httpserver.TestRevokeInvitationIsIdempotent`, `httpserver.TestUpdateInvitationRevokedIsGone`, `httpserver.TestInvitationMethodsHeadAndPaths` |
| MODEL-011 | `memory.TestRevokedInvitationHistoryKeepsPastAndFutureMeetings`, `httpserver.TestInvitationHistoryHTTP`; `invitations.test.tsx` verifies read-only history with details of both formats |
| MODEL-012 | `memory.TestPublicInvitationWindowAndRevokedLookup`, `memory.TestGetPublicAvailabilityReturnsFreeStartsWithRevision`, `httpserver.TestPublicInvitationVisibilityAndMissingHTTP`, `httpserver.TestPublicAvailabilityHTTPReturnsFreeOwnerZoneStarts`; `invitations.test.tsx` asserts public data visibility |
| MODEL-013 | `memory.TestMeetingCreateRacesWithInvitationEditAndRevoke`, `httpserver.TestOpenFormSubmissionErrorPrecedenceHTTP`; `meeting.test.tsx` covers original revision and hiding active data after revoke |

## HTTP handlers — `go test -race ./...`

All tests below call the real `internal/httpserver` handlers through `httptest`.
Store failure injection exercises declared 500 responses. Other contract
fixtures use the real in-memory Store.

| ID | Executable evidence |
| --- | --- |
| HTTP-001 | `TestOwnerScheduleUsesOwnerLocalStartDateAndSortsMeetings`, `TestCreateInvitationHTTP`, `TestInvitationHistoryHTTP`; `memory.TestListInvitationsOrdersNewestThenID` for ordering at its source |
| HTTP-002 | `TestCreateInvitationHTTP`, `TestUpdateInvitationHTTP`, `TestUpdateInvitationStaleRevisionChangesNothing`, `TestUpdateInvitationRevokedIsGone`, `TestUpdateInvitationNotFound`, `TestRevokeInvitationRequiresEmptyBody`, `TestRevokeInvitationIsIdempotent` |
| HTTP-003 | `TestPublicInvitationVisibilityAndMissingHTTP` |
| HTTP-004 | `TestPublicAvailabilityHTTPReturnsFreeOwnerZoneStarts`, `TestPublicAvailabilityQueryIsStrict`, `TestPublicAvailabilityErrors`, `TestAvailabilityContractPreservesRepeatedOffsets` |
| HTTP-005 | `TestMeetingConfirmationHTTP`, `TestOfflineMeetingCommitsEvenIfResponseIsLostAndDoesNotReplay`, `TestOnlineMeetingIsVisibleInOwnerCalendarWithoutLocation` |
| HTTP-006 | `TestOpenFormSubmissionErrorPrecedenceHTTP`, `TestMeetingFormatValidationHTTP`, `TestOfflineMeetingCommitsEvenIfResponseIsLostAndDoesNotReplay` |
| HTTP-007 | `TestValidationEnvelopeHTTP`, `TestOwnerInvitationOptionalFieldsAreOmitted`, `TestMeetingConfirmationHTTP` |
| HTTP-008 | `TestStrictTransportHTTP`, `TestUpdateInvitationRejectsBadRequests`, `TestRevokeInvitationRequiresEmptyBody`, `TestPublicAvailabilityQueryIsStrict`, `TestOfflineMeetingCreateErrorsHTTP`, `TestOwnerCalendarRejectsMalformedQueries` |
| HTTP-009 | `TestDeclaredHTTPContract` validates JSON and generated no-store header; `TestInternalErrorResponses`, `TestPublicAvailabilityRevokedHTTP`, `TestPublicInvitationVisibilityAndMissingHTTP` check safe envelopes |
| HTTP-010 | `TestDeclaredHTTPContract` checks HEAD parity and derives Allow from the declared methods; `TestSPARoutingBoundary`, `TestInvitationMethodsHeadAndPaths`, `TestOwnerScheduleMethodsAndCanonicalPaths` cover canonical URLs |
| HTTP-011 | `TestSPARoutingBoundary`, `TestRouting` |
| HTTP-012 | `TestOfflineMeetingCommitsEvenIfResponseIsLostAndDoesNotReplay`; `npm test` runs `api.test.tsx` mutation retry policy and `invitations.test.tsx` uncertain create |
| HTTP-013 | `TestDeclaredHTTPContract` fails for uncovered OpenAPI operations or statuses; `TestAvailabilityContractPreservesRepeatedOffsets`, `TestMeetingConfirmationHTTP`, `TestOwnerScheduleUsesOwnerLocalStartDateAndSortsMeetings`, `TestInvitationHistoryHTTP` cover variants, and `TestOwnerInvitationOptionalFieldsAreOmitted`, `TestStrictTransportHTTP`, `TestPublicInvitationVisibilityAndMissingHTTP`, `TestPublicAvailabilityRevokedHTTP` cover omission, null and revocation |

## React — `npm test`

| ID | Executable evidence |
| --- | --- |
| FE-001 | `App.test.tsx`, `owner-schedule/pages.test.tsx`, `invitations.test.tsx`, `wizard.test.tsx` (route and local selections) |
| FE-002 | `wizard.test.tsx` asserts activation, request fields, exact key and refetch on focus; `api.test.tsx` mounts with a fresh QueryClient |
| FE-003 | `wizard.test.tsx` tests aborted requests on selection change/unmount and late response isolation |
| FE-004 | `api.test.tsx` GET network/5xx/4xx/abort and no mutation retry; `meeting.test.tsx` confirms no reconnect replay |
| FE-005 | `api.test.tsx` verifies list and detail invalidation on create, edit and revoke and public cache invalidation/removal |
| FE-006 | `api.test.tsx` observes schedule and history refetches and availability invalidation without a public metadata refetch |
| FE-007 | `booking/reducer.test.ts`, `wizard.test.tsx`, `meeting.test.tsx` |
| FE-008 | `invitations/form.test.ts`, `invitations.test.tsx` exercise disabled formats, failed saves and stale edit recovery |
| FE-009 | `meeting.test.tsx` exercises offline and phone fields, format selection, errors and call instructions |
| FE-010 | `meeting.test.tsx` covers slot conflict, stale/revoked open forms, server failure and response loss |
| FE-011 | `owner-schedule/pages.test.tsx`, `wizard.test.tsx`, `invitations.test.tsx`, `meeting.test.tsx` cover loading, empty, missing, revoked and error states |
| FE-012 | `meeting.test.tsx` exercises both confirmation variants and remount |
| FE-013 | `api.test.tsx` checks generated success and error types, abort and network failures |
| FE-014 | `invitations.test.tsx` supplies the clipboard API; `npm run test:e2e` verifies the actual clipboard in `invitation.spec.ts` |
| FE-015 | `meeting.test.tsx` checks storage and remount; `npm run test:e2e` reloads the unfinished and confirmed drafts in `offline-meeting.spec.ts` |

## Production browser and accessibility — `npm run test:e2e`

Playwright builds the embedded production SPA once and starts a fresh Go process
for every test on Chromium desktop and at 390px. Requests use real Owner/Public
routes. Browser interception holds or aborts real requests to expose loading
and disconnected states. The server error mapping is tested with Go and MSW.
Axe scans whole pages with all default rules.

| ID | Executable evidence |
| --- | --- |
| E2E-001 | `invitation.spec.ts` verifies validation, creation, clipboard, stable link after edit, explicit revoke and immutable read-only history |
| E2E-002 | `owner-schedule.spec.ts` compares API agenda with dashboard, follows mini-calendar to a booked offline day, then opens an empty day; `online-meeting.spec.ts` checks the Calendar's original phone snapshots after edit |
| E2E-003 | `offline-meeting.spec.ts` verifies editable default location, confirmation and no phone values |
| E2E-004 | `online-meeting.spec.ts` verifies the full phone confirmation and call instructions |
| E2E-005 | `booking.spec.ts` exercises ordered steps, Back, dependent selection reset and a real day without starts |
| E2E-006 | `offline-meeting.spec.ts` books the selected start through a second actor, checks conflict and preserved draft |
| E2E-007 | `invitation.spec.ts` submits after real edits and revocation and verifies current selection or terminal secrecy and unchanged history |
| E2E-008 | `routes.spec.ts` covers deep links, history and Not Found; `offline-meeting.spec.ts` reloads and probes the absent confirmation URL |
| E2E-009 | Both booking variants run in the `mobile-chromium` project; `online-meeting.spec.ts` asserts the 390px viewport and checks overflow at every scanned state |
| A11Y-001 | `routes`, `owner-schedule`, `invitation`, `booking`, `offline-meeting` and `online-meeting` specs scan normal pages, Invitation list/Calendar/availability/history empty states, loading, missing/Not Found, validation, disconnected reads/writes, stale/occupied starts, revoke and both confirmations |
| A11Y-002 | `invitation.spec.ts` uses Tab/Enter/Space for the Owner lifecycle and asserts navigation, validation and revoke/cancel focus; `online-meeting.spec.ts` uses Tab/Enter and arrows across booking with error description/focus; `booking.spec.ts`, `offline-meeting.spec.ts` and `routes.spec.ts` verify recovery, Back and route focus |

## Production image and gates — `bash scripts/docker-smoke.sh` and `mise run check`

| ID | Executable evidence |
| --- | --- |
| OPS-001 | [`Dockerfile`](../../Dockerfile) pinned build and scratch runtime; [`scripts/docker-smoke.sh`](../../scripts/docker-smoke.sh) uses a read-only container, dropped capabilities, and no new privileges |
| OPS-002 | [`scripts/http-smoke.mjs`](../../scripts/http-smoke.mjs) checks exact health, HTML, and referenced JS assets |
| OPS-003 | `scripts/http-smoke.mjs` verifies Owner/public deep links, missing asset and API fallback boundary |
| OPS-004 | `scripts/docker-smoke.sh` verifies default startup and rejects invalid explicit config in scratch; `go test -race ./...` runs `main.TestInvalidConfigStopsProcessBeforeListen` |
| OPS-005 | `scripts/restart-smoke.mjs` creates an Invitation, restarts the container, then checks the empty list and missing old token |
| OPS-006 | `hk.pkl`: `contract`, `frontend-build`, `markdown`, `workflows`, `agent-instructions`, `shell`, `dockerfile`, `secrets-files`, `secrets-history` |
| OPS-007 | `hk.pkl`: `go`, `go-vulnerabilities`, `npm-vulnerabilities`, `frontend-tests`, `browser-tests` |
| OPS-008 | [`playwright.config.ts`](../../playwright.config.ts) and [`vite.config.ts`](../../vite.config.ts) set zero retries; `quality.yml` uploads retained failure traces, screenshots and browser error contexts |
