import { useEffect, useId, useReducer, useRef, useState } from "react";
import { Link, useNavigate, useParams } from "react-router-dom";
import type { FormEvent, ReactNode } from "react";
import {
  ApiError,
  isUncertainMutationError,
  type Format,
  type MeetingConfirmation,
  type OwnerInvitation,
  type PublicInvitation,
} from "../../api/client";
import {
  useCreateInvitation,
  useInvitation,
  useInvitationHistory,
  useInvitations,
  usePublicInvitation,
  useRevokeInvitation,
} from "../../api/query";
import { Button } from "@/components/ui/button";
import { BookingWizard } from "../booking/wizard";
import { BookingConfirmation } from "../booking/confirmation";
import { MeetingList } from "../owner-schedule/meeting-list";
import { CopyInvitationLink } from "./copy-link";
import { InvitationFields, useInvitationErrorFocus } from "./fields";
import { initialInvitationFormState, invitationFormReducer, toCreateInvitationInput } from "./form";
import { invitationErrorMessage } from "./validation";

function formatLabel(format: Format): string {
  return format === "offline" ? "Офлайн" : "Онлайн";
}

function formatList(formats: Format[]): string {
  return formats.map(formatLabel).join(", ");
}

function durationsLabel(durations: number[]): string {
  return durations.map((duration) => `${duration} мин`).join(", ");
}

function StatusBadge({ status }: { status: OwnerInvitation["status"] }) {
  const active = status === "active";
  return (
    <span
      className={
        active
          ? "rounded-full bg-secondary px-2 py-1 text-xs font-medium text-secondary-foreground"
          : "rounded-full bg-muted px-2 py-1 text-xs font-medium text-muted-foreground"
      }
    >
      {active ? "Активно" : "Отозвано"}
    </span>
  );
}

function LoadingState({ children }: { children: ReactNode }) {
  return <output className="block text-muted-foreground">{children}</output>;
}

function RetryState({ message, onRetry }: { message: string; onRetry: () => void }) {
  return (
    <div role="alert" className="space-y-3 rounded-xl border border-destructive/30 p-4">
      <p className="text-destructive">{message}</p>
      <Button
        type="button"
        variant="outline"
        size="sm"
        onClick={(event) => {
          event.currentTarget.closest("main")?.querySelector("h1")?.focus();
          onRetry();
        }}
      >
        Повторить
      </Button>
    </div>
  );
}

export function InvitationsPage({ selectedId }: { selectedId?: string }) {
  const Heading = selectedId ? "h2" : "h1";
  const query = useInvitations();
  return (
    <section aria-label="Список приглашений" className="min-w-0 space-y-6">
      <div className="flex flex-wrap items-start justify-between gap-4">
        <Heading tabIndex={-1} className="text-3xl font-semibold">
          Приглашения
        </Heading>
        <Button asChild>
          <Link to="/owner/invitations/new">Создать приглашение</Link>
        </Button>
      </div>
      {query.isPending ? (
        <LoadingState>Загрузка приглашений…</LoadingState>
      ) : query.isError ? (
        <RetryState
          message="Не удалось загрузить приглашения."
          onRetry={() => void query.refetch()}
        />
      ) : query.data.invitations.length === 0 ? (
        <p className="text-muted-foreground">Приглашений пока нет.</p>
      ) : (
        <ul className="space-y-4">
          {query.data.invitations.map((invitation) => (
            <li
              key={invitation.id}
              className="space-y-3 rounded-xl border border-border bg-card p-4"
            >
              <div className="flex flex-wrap items-center justify-between gap-2">
                <Link
                  aria-current={invitation.id === selectedId ? "page" : undefined}
                  className="break-all font-medium underline aria-[current=page]:font-bold focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
                  to={`/owner/invitations/${invitation.id}`}
                >
                  {invitation.name}
                </Link>
                <StatusBadge status={invitation.status} />
              </div>
              <p className="text-sm text-muted-foreground">
                {formatList(invitation.formats)} · {durationsLabel(invitation.durationsMinutes)}
              </p>
              {!selectedId && invitation.status === "active" ? (
                <CopyInvitationLink
                  publicPath={invitation.publicPath}
                  label={`Скопировать ссылку для «${invitation.name}»`}
                />
              ) : null}
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}

export function InvitationDetailPage() {
  const { id = "" } = useParams();
  const query = useInvitation(id);
  const notFound = query.error instanceof ApiError && query.error.status === 404;

  return (
    <div className="lg:grid lg:grid-cols-[minmax(12rem,1fr)_minmax(0,2fr)] lg:items-start lg:gap-6">
      <div className="hidden lg:block">
        <InvitationsPage selectedId={id} />
      </div>
      <section className="space-y-6">
        <div className="space-y-3">
          <Link
            className="text-sm underline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
            to="/owner/invitations"
          >
            ← К приглашениям
          </Link>
          <h1 tabIndex={-1} className="text-3xl font-semibold">
            Приглашение
          </h1>
        </div>
        {query.isPending ? (
          <LoadingState>Загрузка приглашения…</LoadingState>
        ) : query.isError ? (
          notFound ? (
            <p className="text-muted-foreground">Приглашение не найдено.</p>
          ) : (
            <RetryState
              message="Не удалось загрузить приглашение."
              onRetry={() => void query.refetch()}
            />
          )
        ) : (
          <>
            <InvitationDetails key={id} invitation={query.data} />
            <InvitationHistory invitationId={query.data.id} />
          </>
        )}
      </section>
    </div>
  );
}

function InvitationHistory({ invitationId }: { invitationId: string }) {
  const query = useInvitationHistory(invitationId);
  const heading = useId();
  return (
    <section aria-labelledby={heading} className="space-y-3">
      <h2 id={heading} className="text-xl font-semibold">
        История встреч
      </h2>
      {query.isPending ? (
        <LoadingState>Загрузка истории встреч…</LoadingState>
      ) : query.isError ? (
        <RetryState
          message="Не удалось загрузить историю встреч."
          onRetry={() => void query.refetch()}
        />
      ) : (
        <MeetingList meetings={query.data.meetings} empty="По этому приглашению пока нет встреч." />
      )}
    </section>
  );
}

function InvitationDetails({ invitation }: { invitation: OwnerInvitation }) {
  const heading = useRef<HTMLHeadingElement>(null);
  const previousStatus = useRef(invitation.status);
  useEffect(() => {
    if (previousStatus.current === "active" && invitation.status === "revoked") {
      heading.current?.focus();
    }
    previousStatus.current = invitation.status;
  }, [invitation.status]);

  return (
    <article className="space-y-6 rounded-xl border border-border bg-card p-4 sm:p-6">
      <header className="flex flex-wrap items-center justify-between gap-3">
        <h2 ref={heading} tabIndex={-1} className="text-xl font-semibold">
          {invitation.name}
        </h2>
        <StatusBadge status={invitation.status} />
      </header>
      {invitation.description ? (
        <section className="space-y-1">
          <h3 className="text-sm font-medium text-muted-foreground">Описание для желающих</h3>
          <p className="whitespace-pre-line">{invitation.description}</p>
        </section>
      ) : null}
      <dl className="grid gap-4 sm:grid-cols-2">
        <div>
          <dt className="text-sm font-medium text-muted-foreground">Длительности</dt>
          <dd>{durationsLabel(invitation.durationsMinutes)}</dd>
        </div>
        <div>
          <dt className="text-sm font-medium text-muted-foreground">Форматы встречи</dt>
          <dd>{formatList(invitation.formats)}</dd>
        </div>
        {invitation.defaultOfflineLocation ? (
          <div>
            <dt className="text-sm font-medium text-muted-foreground">Место по умолчанию</dt>
            <dd>{invitation.defaultOfflineLocation}</dd>
          </div>
        ) : null}
        {invitation.ownerPhone ? (
          <div>
            <dt className="text-sm font-medium text-muted-foreground">Телефон владельца</dt>
            <dd>{invitation.ownerPhone}</dd>
          </div>
        ) : null}
      </dl>
      {invitation.status === "active" ? (
        <section className="space-y-2">
          <h3 className="text-sm font-medium text-muted-foreground">Публичная ссылка</h3>
          <CopyInvitationLink publicPath={invitation.publicPath} />
        </section>
      ) : (
        <output className="block text-muted-foreground">
          Приглашение отозвано: желающие не могут открыть его по ссылке.
        </output>
      )}
      {invitation.status === "active" ? (
        <section className="space-y-3" aria-label="Действия с приглашением">
          <h3 className="text-sm font-medium text-muted-foreground">Управление</h3>
          <div className="flex flex-wrap items-center gap-3">
            <Button asChild>
              <Link to={`/owner/invitations/${invitation.id}/edit`}>Изменить</Link>
            </Button>
            <RevokeInvitationControl invitationId={invitation.id} name={invitation.name} />
          </div>
        </section>
      ) : null}
    </article>
  );
}

function RevokeInvitationControl({ invitationId, name }: { invitationId: string; name: string }) {
  const [confirming, setConfirming] = useState(false);
  const mutation = useRevokeInvitation();
  const trigger = useRef<HTMLButtonElement>(null);
  const cancel = useRef<HTMLButtonElement>(null);
  const error = useRef<HTMLParagraphElement>(null);
  const wasConfirming = useRef(false);
  useEffect(() => {
    if (confirming) cancel.current?.focus();
    else if (wasConfirming.current) trigger.current?.focus();
    wasConfirming.current = confirming;
  }, [confirming]);
  useEffect(() => {
    if (mutation.isError) error.current?.focus();
  }, [mutation.isError]);

  if (!confirming) {
    return (
      <Button ref={trigger} type="button" variant="outline" onClick={() => setConfirming(true)}>
        Отозвать приглашение
      </Button>
    );
  }

  return (
    <fieldset
      aria-label="Подтверждение отзова приглашения"
      className="w-full space-y-3 rounded-xl border border-destructive/30 p-4"
    >
      <legend className="text-sm font-medium">Отзыв приглашения</legend>
      <p>
        Отозвать приглашение «{name}»? Желающие перестанут открывать ссылку, действие необратимо.
      </p>
      {mutation.isError ? (
        <p ref={error} role="alert" tabIndex={-1} className="text-sm text-destructive">
          {invitationErrorMessage(mutation.error)}
        </p>
      ) : null}
      <div className="flex flex-wrap gap-3">
        <Button
          type="button"
          variant="secondary"
          disabled={mutation.isPending}
          onClick={() => mutation.mutate(invitationId)}
        >
          {mutation.isPending ? "Отзываем…" : "Да, отозвать"}
        </Button>
        <Button
          ref={cancel}
          type="button"
          variant="outline"
          disabled={mutation.isPending}
          onClick={() => setConfirming(false)}
        >
          Оставить активным
        </Button>
      </div>
    </fieldset>
  );
}

export function CreateInvitationPage() {
  const [state, dispatch] = useReducer(invitationFormReducer, initialInvitationFormState);
  const mutation = useCreateInvitation();
  const form = useInvitationErrorFocus(mutation.error);
  const navigate = useNavigate();
  const uncertain = mutation.isError && isUncertainMutationError(mutation.error);

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (uncertain || mutation.isPending) {
      return;
    }
    mutation.mutate(toCreateInvitationInput(state), {
      onSuccess: (created) => {
        void navigate(`/owner/invitations/${created.id}`);
      },
    });
  }

  return (
    <section className="space-y-6">
      <div className="space-y-3">
        <Link
          className="text-sm underline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
          to="/owner/invitations"
        >
          ← К приглашениям
        </Link>
        <h1 tabIndex={-1} className="text-3xl font-semibold">
          Новое приглашение
        </h1>
      </div>
      <form ref={form} className="max-w-2xl space-y-6" noValidate onSubmit={handleSubmit}>
        <InvitationFields state={state} dispatch={dispatch} error={mutation.error} />

        {mutation.isError ? (
          <div
            role="alert"
            tabIndex={-1}
            className="space-y-2 rounded-md border border-destructive/30 p-3 text-sm text-destructive"
          >
            {uncertain ? (
              <>
                <p>Приглашение могло быть создано. Проверьте список перед повтором.</p>
                <Link className="inline-block underline" to="/owner/invitations">
                  Проверить список приглашений
                </Link>
              </>
            ) : (
              <p>{invitationErrorMessage(mutation.error)}</p>
            )}
          </div>
        ) : null}

        <div className="flex flex-wrap items-center gap-3">
          <Button type="submit" disabled={mutation.isPending || uncertain}>
            {mutation.isPending ? "Создаём…" : "Создать приглашение"}
          </Button>
          <Link
            className="text-sm underline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
            to="/owner/invitations"
          >
            Отмена
          </Link>
        </div>
      </form>
    </section>
  );
}

export function PublicInvitationPage() {
  const { token = "" } = useParams();
  return <PublicInvitationFlow key={token} token={token} />;
}

function PublicInvitationFlow({ token }: { token: string }) {
  const query = usePublicInvitation(token);
  const [terminalStatus, setTerminalStatus] = useState<404 | 410>();
  const queryStatus = query.error instanceof ApiError ? query.error.status : undefined;
  // Keep the offer the Wisher opened. A background refetch must not silently
  // replace the draft or submit it with a revision the Wisher did not choose.
  const [offer, setOffer] = useState<PublicInvitation>();
  const [restarted, setRestarted] = useState(false);
  const [confirmation, setConfirmation] = useState<{
    meeting: MeetingConfirmation;
    ownerTimeZone: string;
  }>();

  if (!terminalStatus && (queryStatus === 404 || queryStatus === 410)) {
    setTerminalStatus(queryStatus);
    setOffer(undefined);
  }

  async function refreshOffer() {
    const result = await query.refetch();
    if (result.isSuccess && result.data.revision !== offer?.revision) {
      setOffer(result.data);
      setRestarted(true);
    }
  }

  return (
    <main
      className={`mx-auto space-y-6 p-6 sm:p-10 ${offer && !confirmation ? "max-w-5xl" : "max-w-2xl"}`}
    >
      <div className="space-y-2">
        <Link
          className="inline-block text-sm font-medium text-muted-foreground focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
          to="/"
        >
          Регистратура
        </Link>
        <h1 tabIndex={-1} className="text-3xl font-semibold">
          Запись на встречу
        </h1>
      </div>
      {confirmation ? (
        <BookingConfirmation {...confirmation} />
      ) : terminalStatus ? (
        <UnavailableInvitation status={terminalStatus} />
      ) : offer ? (
        <>
          {restarted ? (
            <p role="alert">Условия приглашения изменились. Выберите параметры заново.</p>
          ) : null}
          <BookingWizard
            key={offer.revision}
            token={token}
            invitation={offer}
            onExit={() => {
              setOffer(undefined);
              setRestarted(false);
            }}
            onBooked={(meeting) => setConfirmation({ meeting, ownerTimeZone: offer.ownerTimeZone })}
            onInvitationStale={() => {
              setRestarted(false);
              void refreshOffer();
            }}
            onInvitationUnavailable={(status) => {
              setTerminalStatus(status);
              setOffer(undefined);
            }}
            refreshingInvitation={query.isFetching}
          />
        </>
      ) : query.isPending || (query.isSuccess && !query.isFetchedAfterMount) ? (
        <LoadingState>Загружаем приглашение…</LoadingState>
      ) : query.isError ? (
        <RetryState
          message="Не удалось загрузить приглашение."
          onRetry={() => void query.refetch()}
        />
      ) : (
        <PublicInvitationDetails invitation={query.data} onStart={() => setOffer(query.data)} />
      )}
    </main>
  );
}

function UnavailableInvitation({ status }: { status: 404 | 410 }) {
  const heading = useRef<HTMLHeadingElement>(null);
  useEffect(() => heading.current?.focus(), []);
  return (
    <div role="alert" className="space-y-2 rounded-xl border border-border bg-card p-4">
      <h2 ref={heading} tabIndex={-1} className="text-xl font-semibold">
        {status === 410 ? "Приглашение отозвано" : "Приглашение не найдено"}
      </h2>
      <p className="text-muted-foreground">
        {status === 410
          ? "Владелец отозвал это приглашение. Записаться по ссылке больше нельзя."
          : "Ссылка не найдена. Проверьте адрес или запросите новую ссылку у владельца."}
      </p>
    </div>
  );
}

function PublicInvitationDetails({
  invitation,
  onStart,
}: {
  invitation: PublicInvitation;
  onStart: () => void;
}) {
  return (
    <article className="space-y-6 rounded-xl border border-border bg-card p-4 sm:p-6">
      {invitation.description ? (
        <p className="whitespace-pre-line text-lg">{invitation.description}</p>
      ) : null}
      <section className="space-y-2">
        <h2 className="text-lg font-semibold">Длительность встречи</h2>
        <ul className="flex flex-wrap gap-2">
          {invitation.durationsMinutes.map((duration) => (
            <li key={duration} className="rounded-full bg-secondary px-3 py-1 text-sm">
              {duration} мин
            </li>
          ))}
        </ul>
      </section>
      <section className="space-y-2">
        <h2 className="text-lg font-semibold">Формат встречи</h2>
        <ul className="space-y-2">
          {invitation.formats.map((format) => (
            <li key={format}>
              <span className="font-medium">{formatLabel(format)}</span>
              {format === "offline" && invitation.defaultOfflineLocation ? (
                <span className="text-muted-foreground">
                  {" "}
                  · место по умолчанию: {invitation.defaultOfflineLocation}
                </span>
              ) : null}
              {format === "online" && invitation.ownerPhone ? (
                <span className="text-muted-foreground">
                  {" "}
                  · желающий звонит владельцу: {invitation.ownerPhone}
                </span>
              ) : null}
            </li>
          ))}
        </ul>
      </section>
      <Button type="button" onClick={onStart}>
        Выбрать время
      </Button>
    </article>
  );
}
