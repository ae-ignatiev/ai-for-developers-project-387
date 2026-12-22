import { useEffect, useReducer, useRef, useState } from "react";
import type { FormEvent } from "react";
import { Link, useNavigate, useParams } from "react-router-dom";
import { ApiError, type OwnerInvitation } from "../../api/client";
import { useInvitation, useUpdateInvitation } from "../../api/query";
import { Button } from "@/components/ui/button";
import { InvitationFields, useInvitationErrorFocus } from "./fields";
import { invitationFormReducer, invitationFormStateFrom, toUpdateInvitationInput } from "./form";
import { invitationErrorMessage } from "./validation";

type RefreshResult = { isError: boolean };

function InvitationEditor({
  invitation,
  staleNotice,
  onStaleNoticeChange,
  refreshDetail,
}: {
  invitation: OwnerInvitation;
  staleNotice: boolean;
  onStaleNoticeChange: (stale: boolean) => void;
  refreshDetail: () => Promise<RefreshResult>;
}) {
  const [state, dispatch] = useReducer(invitationFormReducer, invitationFormStateFrom(invitation));
  const mutation = useUpdateInvitation();
  const navigate = useNavigate();
  const form = useInvitationErrorFocus(mutation.error);
  const notice = useRef<HTMLOutputElement>(null);
  useEffect(() => {
    if (staleNotice) notice.current?.focus();
  }, [staleNotice]);

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    onStaleNoticeChange(false);
    mutation.mutate(
      { invitationId: invitation.id, input: toUpdateInvitationInput(state, invitation.revision) },
      {
        onSuccess: (updated) => {
          void navigate(`/owner/invitations/${updated.id}`);
        },
        onError: (error) => {
          if (error instanceof ApiError && error.status === 409) {
            // A stale editor must show the current server state before the
            // Owner makes an explicit new decision; never retry silently.
            void refreshDetail().then((result) => {
              if (!result.isError) {
                onStaleNoticeChange(true);
              }
            });
          }
        },
      },
    );
  }

  return (
    <form ref={form} className="max-w-2xl space-y-6" noValidate onSubmit={handleSubmit}>
      <InvitationFields state={state} dispatch={dispatch} error={mutation.error} />

      {staleNotice ? (
        <output
          ref={notice}
          tabIndex={-1}
          className="block rounded-md border border-border bg-muted p-3 text-sm text-foreground"
        >
          Приглашение изменилось, пока вы редактировали. Мы показали актуальные значения — проверьте
          их и сохраните ещё раз.
        </output>
      ) : mutation.isError ? (
        <p
          role="alert"
          tabIndex={-1}
          className="rounded-md border border-destructive/30 p-3 text-sm text-destructive"
        >
          {invitationErrorMessage(mutation.error)}
        </p>
      ) : null}

      <div className="flex flex-wrap items-center gap-3">
        <Button type="submit" disabled={mutation.isPending}>
          {mutation.isPending ? "Сохраняем…" : "Сохранить"}
        </Button>
        <Link
          className="text-sm underline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
          to={`/owner/invitations/${invitation.id}`}
        >
          Отмена
        </Link>
      </div>
    </form>
  );
}

export function EditInvitationPage() {
  const { id = "" } = useParams();
  const query = useInvitation(id);
  const [staleNotice, setStaleNotice] = useState(false);
  const notFound = query.error instanceof ApiError && query.error.status === 404;

  return (
    <section className="space-y-6">
      <div className="space-y-3">
        <Link
          className="text-sm underline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
          to={`/owner/invitations/${id}`}
        >
          ← К приглашению
        </Link>
        <h1 tabIndex={-1} className="text-3xl font-semibold">
          Редактирование приглашения
        </h1>
      </div>
      {query.isPending ? (
        <output className="block text-muted-foreground">Загрузка приглашения…</output>
      ) : query.isError ? (
        notFound ? (
          <p className="text-muted-foreground">Приглашение не найдено.</p>
        ) : (
          <div role="alert" className="space-y-3 rounded-xl border border-destructive/30 p-4">
            <p className="text-destructive">Не удалось загрузить приглашение.</p>
            <Button type="button" variant="outline" size="sm" onClick={() => void query.refetch()}>
              Повторить
            </Button>
          </div>
        )
      ) : query.data.status === "revoked" ? (
        <div className="space-y-3 rounded-xl border border-border bg-card p-4">
          <output className="block">Отозванное приглашение редактировать нельзя.</output>
          <Link
            className="text-sm underline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
            to={`/owner/invitations/${id}`}
          >
            К приглашению
          </Link>
        </div>
      ) : (
        <InvitationEditor
          key={query.data.revision}
          invitation={query.data}
          staleNotice={staleNotice}
          onStaleNoticeChange={setStaleNotice}
          refreshDetail={async () => {
            const result = await query.refetch();
            return { isError: result.isError };
          }}
        />
      )}
    </section>
  );
}
