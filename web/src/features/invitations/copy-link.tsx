import { useState } from "react";
import { Button } from "@/components/ui/button";

export function invitationUrl(publicPath: string): string {
  return `${window.location.origin}${publicPath}`;
}

export function CopyInvitationLink({
  publicPath,
  label = "Скопировать ссылку",
}: {
  publicPath: string;
  label?: string;
}) {
  const [feedback, setFeedback] = useState<{ kind: "success" | "error"; message: string } | null>(
    null,
  );
  const url = invitationUrl(publicPath);

  async function handleCopy() {
    try {
      if (!navigator.clipboard || typeof navigator.clipboard.writeText !== "function") {
        throw new Error("Clipboard is unavailable");
      }
      await navigator.clipboard.writeText(url);
      setFeedback({ kind: "success", message: "Ссылка скопирована" });
    } catch {
      setFeedback({
        kind: "error",
        message: `Не удалось скопировать ссылку. Скопируйте её вручную: ${url}`,
      });
    }
  }

  return (
    <div className="flex min-w-0 flex-col gap-2">
      <div className="flex min-w-0 flex-wrap items-center gap-2">
        <code className="min-w-0 rounded-md bg-muted px-2 py-1 text-sm break-all">{url}</code>
        <Button
          type="button"
          variant="outline"
          size="sm"
          aria-label={label}
          onClick={() => void handleCopy()}
        >
          Скопировать ссылку
        </Button>
      </div>
      {feedback ? (
        <output
          className={
            feedback.kind === "error"
              ? "block text-sm text-destructive"
              : "block text-sm text-primary"
          }
        >
          {feedback.message}
        </output>
      ) : null}
    </div>
  );
}
