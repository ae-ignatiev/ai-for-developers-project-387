import { QueryClientProvider } from "@tanstack/react-query";
import { useEffect, useRef, useState } from "react";
import { Link, NavLink, Outlet, Route, Routes, useLocation } from "react-router-dom";
import { createQueryClient } from "./api/query";
import {
  CreateInvitationPage,
  InvitationDetailPage,
  InvitationsPage,
  PublicInvitationPage,
} from "./features/invitations/pages";
import { EditInvitationPage } from "./features/invitations/editor";
import { CalendarPage, DashboardPage } from "./features/owner-schedule/pages";

function OwnerLayout() {
  const { pathname } = useLocation();
  const main = useRef<HTMLElement>(null);
  useEffect(() => {
    main.current?.querySelector("h1")?.focus();
  }, [pathname]);

  return (
    <div className="min-h-svh bg-background text-foreground md:grid md:grid-cols-[15rem_1fr]">
      <header className="border-b p-6 md:border-r md:border-b-0">
        <Link
          className="font-semibold focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
          to="/owner"
        >
          Регистратура
        </Link>
        <nav aria-label="Кабинет владельца" className="mt-6 flex gap-4 md:flex-col">
          {[
            ["/owner", "Главная"],
            ["/owner/calendar", "Календарь"],
            ["/owner/invitations", "Приглашения"],
          ].map(([to, label]) => (
            <NavLink
              key={to}
              end={to === "/owner"}
              className={({ isActive }) =>
                `rounded-md px-3 py-2 focus-visible:outline-2 focus-visible:outline-primary ${isActive ? "bg-primary text-primary-foreground" : "hover:bg-muted"}`
              }
              to={to}
            >
              {label}
            </NavLink>
          ))}
        </nav>
      </header>
      <main ref={main} className="min-w-0 p-6 md:p-10">
        <Outlet />
      </main>
    </div>
  );
}

function Page({ title }: { title: string }) {
  return (
    <h1 tabIndex={-1} className="text-3xl font-semibold">
      {title}
    </h1>
  );
}

function NotFound({ insideOwner = false }: { insideOwner?: boolean }) {
  const Container = insideOwner ? "section" : "main";
  return (
    <Container className="p-8">
      <Page title="Страница не найдена" />
      <Link
        className="mt-6 inline-block underline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
        to="/owner"
      >
        На главную
      </Link>
    </Container>
  );
}

function Home() {
  const [status, setStatus] = useState("Проверяем доступность сервиса");
  useEffect(() => {
    const controller = new AbortController();
    fetch("/api/healthz", { signal: controller.signal })
      .then((response) => {
        if (!response.ok) throw new Error("Health check failed");
        setStatus("Сервис доступен");
      })
      .catch(() => {
        if (!controller.signal.aborted) setStatus("Сервис недоступен");
      });
    return () => controller.abort();
  }, []);
  return (
    <main className="p-8">
      <Page title="Регистратура" />
      <output className="mt-4 block">{status}</output>
      <Link
        className="mt-4 inline-block underline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
        to="/owner"
      >
        Кабинет владельца
      </Link>
    </main>
  );
}

export default function App() {
  const [queryClient] = useState(createQueryClient);
  return (
    <QueryClientProvider client={queryClient}>
      <Routes>
        <Route path="/" element={<Home />} />
        <Route path="/owner" element={<OwnerLayout />}>
          <Route index element={<DashboardPage />} />
          <Route path="calendar" element={<CalendarPage />} />
          <Route path="invitations" element={<InvitationsPage />} />
          <Route path="invitations/new" element={<CreateInvitationPage />} />
          <Route path="invitations/:id/edit" element={<EditInvitationPage />} />
          <Route path="invitations/:id" element={<InvitationDetailPage />} />
          <Route path="*" element={<NotFound insideOwner />} />
        </Route>
        <Route path="/i/:token" element={<PublicInvitationPage />} />
        <Route path="*" element={<NotFound />} />
      </Routes>
    </QueryClientProvider>
  );
}
