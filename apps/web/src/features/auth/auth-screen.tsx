"use client";

import Link from "next/link";
import type { FormEvent } from "react";
import { useState } from "react";
import { ArrowRight, Github, Mail, ShieldCheck, Sparkles } from "lucide-react";

type AuthMode = "sign-in" | "register" | "forgot-password";
type OAuthProvider = "github" | "google";

type AuthScreenProps = {
  mode: AuthMode;
};

const platformShowcase = [
  {
    label: "Codeforces",
    metric: "Rating sync",
    color: "#adc6ff",
    accent: "#ff6b6b",
  },
  {
    label: "LeetCode",
    metric: "Problem history",
    color: "#f5a623",
    accent: "#2fd9f4",
  },
  {
    label: "CodeChef",
    metric: "Contest profile",
    color: "#ddb7ff",
    accent: "#d7a86e",
  },
];

const modeCopy = {
  "sign-in": {
    eyebrow: "coach engine access",
    title: "Welcome back.",
    body: "Sign in to connect handles, review synced profiles, and keep your competitive programming workflow in one place.",
    button: "Sign in",
    alternate: "Need an account?",
    alternateHref: "/register",
    alternateLabel: "Create one",
  },
  register: {
    eyebrow: "new profile setup",
    title: "Create your account.",
    body: "Start with auth and profile connections. Analytics, study plans, and recommendations will plug into backend APIs as they land.",
    button: "Create account",
    alternate: "Already registered?",
    alternateHref: "/",
    alternateLabel: "Sign in",
  },
  "forgot-password": {
    eyebrow: "account recovery",
    title: "Reset password.",
    body: "Enter your email and the backend auth service will send a recovery link once the endpoint is connected.",
    button: "Send reset link",
    alternate: "Remembered it?",
    alternateHref: "/",
    alternateLabel: "Back to sign in",
  },
} satisfies Record<AuthMode, Record<string, string>>;

import { supabase } from "@/lib/supabase";
import { useRouter } from "next/navigation";

export function AuthScreen({ mode }: AuthScreenProps) {
  const router = useRouter();
  const copy = modeCopy[mode];
  const [name, setName] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [message, setMessage] = useState<string | null>(null);
  const [isSubmitting, setIsSubmitting] = useState(false);

  async function handlePasswordSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setMessage(null);
    setIsSubmitting(true);

    try {
      if (mode === "forgot-password") {
        const { error } = await supabase.auth.resetPasswordForEmail(email);
        if (error) throw error;
        setMessage("Check your email for the password reset link!");
      } else if (mode === "sign-in") {
        const { error } = await supabase.auth.signInWithPassword({
          email,
          password,
        });
        if (error) throw error;
        router.push("/dashboard");
      } else {
        const { error } = await supabase.auth.signUp({
          email,
          password,
          options: {
            data: { full_name: name },
          },
        });
        if (error) throw error;
        setMessage("Success! Check your email to confirm your account.");
      }
    } catch (err: any) {
      setMessage(err.message || "An unexpected error occurred");
    } finally {
      setIsSubmitting(false);
    }
  }

  async function handleOAuth(provider: OAuthProvider) {
    try {
      const { error } = await supabase.auth.signInWithOAuth({
        provider,
        options: {
          redirectTo: `${window.location.origin}/dashboard`,
        },
      });
      if (error) throw error;
    } catch (err: any) {
      setMessage(err.message || "OAuth failed");
    }
  }

  return (
    <main className="relative min-h-screen overflow-hidden bg-background px-5 py-6 text-foreground">
      <div className="pointer-events-none absolute left-1/2 top-0 h-72 w-72 -translate-x-1/2 rounded-full bg-primary/10 blur-3xl" />
      <div className="pointer-events-none absolute bottom-0 right-0 h-80 w-80 rounded-full bg-tertiary/10 blur-3xl" />

      <header className="relative z-10 mx-auto flex max-w-6xl items-center justify-between">
        <Link href="/" className="font-serif text-2xl font-bold text-primary">
          CODEPULSE
        </Link>
        <nav className="flex items-center gap-3 text-xs text-muted-foreground">
          <Link className="hover:text-primary" href="/dashboard">
            Dashboard preview
          </Link>
          <span className="hidden h-1 w-1 rounded-full bg-border sm:block" />
          <span className="hidden font-mono uppercase sm:inline">api-ready frontend</span>
        </nav>
      </header>

      <section className="relative z-10 mx-auto grid min-h-[calc(100vh-72px)] max-w-6xl items-center gap-8 py-10 lg:grid-cols-[1fr_440px]">
        <div className="max-w-2xl">
          <div className="mb-5 inline-flex items-center gap-2 rounded-full border border-primary/20 bg-primary/10 px-3 py-1">
            <Sparkles className="h-3.5 w-3.5 text-primary" aria-hidden="true" />
            <span className="font-mono text-[11px] uppercase text-primary">
              {copy.eyebrow}
            </span>
          </div>
          <h1 className="max-w-xl text-5xl font-bold leading-tight text-foreground sm:text-6xl">
            Practice smarter with backend-owned CP analytics.
          </h1>
          <p className="mt-5 max-w-xl text-base leading-7 text-muted-foreground">
            Connect Codeforces, LeetCode, and CodeChef handles. The frontend stays
            lean while the Go backend owns sync, analysis, and daily planning.
          </p>
          <div className="mt-8 grid max-w-xl gap-3 sm:grid-cols-3">
            {platformShowcase.map((platform) => (
              <div
                className="glass-panel relative overflow-hidden rounded-lg px-3 py-3"
                key={platform.label}
                style={{
                  borderColor: `${platform.color}33`,
                  boxShadow: `inset 0 -2px 0 ${platform.accent}`,
                }}
              >
                <div
                  className="absolute right-3 top-3 h-2 w-2 rounded-full"
                  style={{ backgroundColor: platform.color }}
                />
                <p
                  className="font-mono text-[11px] uppercase"
                  style={{ color: platform.color }}
                >
                  {platform.label}
                </p>
                <p className="mt-2 text-xs text-muted-foreground">
                  {platform.metric}
                </p>
              </div>
            ))}
          </div>
        </div>

        <div className="glass-panel rounded-xl p-5 shadow-glow">
          <div className="mb-5 border-b border-white/10 pb-4">
            <p className="font-mono text-[11px] uppercase text-tertiary">{copy.eyebrow}</p>
            <h2 className="mt-2 text-2xl font-semibold">{copy.title}</h2>
            <p className="mt-2 text-sm leading-6 text-muted-foreground">{copy.body}</p>
          </div>

          {mode !== "forgot-password" ? (
            <div className="grid gap-2 sm:grid-cols-2">
              <button
                className="flex h-11 items-center justify-center gap-2 rounded-md border border-white/10 bg-white/[0.03] text-sm font-semibold hover:border-primary/40"
                type="button"
                onClick={() => handleOAuth("github")}
              >
                <Github className="h-4 w-4" aria-hidden="true" />
                GitHub
              </button>
              <button
                className="flex h-11 items-center justify-center gap-2 rounded-md border border-white/10 bg-white/[0.03] text-sm font-semibold hover:border-primary/40"
                type="button"
                onClick={() => handleOAuth("google")}
              >
                <Mail className="h-4 w-4" aria-hidden="true" />
                Google
              </button>
            </div>
          ) : null}

          {mode !== "forgot-password" ? (
            <div className="my-5 flex items-center gap-3">
              <div className="h-px flex-1 bg-white/10" />
              <span className="font-mono text-[10px] uppercase text-muted-foreground">
                email auth
              </span>
              <div className="h-px flex-1 bg-white/10" />
            </div>
          ) : null}

          <form className="space-y-4" onSubmit={handlePasswordSubmit}>
            {mode === "register" ? (
              <label className="block text-sm font-medium">
                Name
                <input
                  className="focus-ring mt-2 h-11 w-full rounded-md border border-white/10 bg-black px-3 font-mono text-sm text-foreground"
                  value={name}
                  onChange={(event) => setName(event.target.value)}
                  placeholder="Ritik"
                  required
                />
              </label>
            ) : null}

            <label className="block text-sm font-medium">
              Email
              <input
                className="focus-ring mt-2 h-11 w-full rounded-md border border-white/10 bg-black px-3 font-mono text-sm text-foreground"
                type="email"
                value={email}
                onChange={(event) => setEmail(event.target.value)}
                placeholder="you@example.com"
                required
              />
            </label>

            {mode !== "forgot-password" ? (
              <label className="block text-sm font-medium">
                Password
                <input
                  className="focus-ring mt-2 h-11 w-full rounded-md border border-white/10 bg-black px-3 font-mono text-sm text-foreground"
                  type="password"
                  value={password}
                  onChange={(event) => setPassword(event.target.value)}
                  minLength={6}
                  placeholder="password"
                  required
                />
              </label>
            ) : null}

            {mode === "sign-in" ? (
              <div className="flex justify-end">
                <Link className="text-xs text-primary hover:text-tertiary" href="/forgot-password">
                  Forgot password?
                </Link>
              </div>
            ) : null}

            {message ? (
              <p className="rounded-md border border-white/10 bg-white/[0.03] px-3 py-2 text-xs text-muted-foreground">
                {message}
              </p>
            ) : null}

            <button
              className="flex h-11 w-full items-center justify-center gap-2 rounded-md bg-primary px-4 text-sm font-bold text-primary-foreground shadow-glow disabled:opacity-60"
              type="submit"
              disabled={isSubmitting}
            >
              {isSubmitting ? "Working..." : copy.button}
              <ArrowRight className="h-4 w-4" aria-hidden="true" />
            </button>
          </form>

          <div className="mt-5 flex items-center justify-between border-t border-white/10 pt-4 text-sm text-muted-foreground">
            <span>{copy.alternate}</span>
            <Link className="font-semibold text-primary hover:text-tertiary" href={copy.alternateHref}>
              {copy.alternateLabel}
            </Link>
          </div>

          <div className="mt-5 flex items-start gap-2 rounded-md border border-tertiary/20 bg-tertiary/5 p-3 text-xs leading-5 text-muted-foreground">
            <ShieldCheck className="mt-0.5 h-4 w-4 shrink-0 text-tertiary" aria-hidden="true" />
            <span>
              API integration point: backend auth should return an app token.
              Store it client-side, then send it as bearer auth to{" "}
              <code className="font-mono text-primary">/me</code> and{" "}
              <code className="font-mono text-primary">/profiles</code>.
            </span>
          </div>
        </div>
      </section>
    </main>
  );
}
