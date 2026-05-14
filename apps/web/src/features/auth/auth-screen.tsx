"use client";

import Link from "next/link";
import type { FormEvent } from "react";
import { useState } from "react";
import { ArrowRight, Github, Mail, Sparkles } from "lucide-react";
import { apiBaseUrl, apiPost } from "@/lib/api";
import { useRouter } from "next/navigation";

type AuthMode = "sign-in" | "register" | "forgot-password" | "verify";
type OAuthProvider = "github" | "google";

type AuthScreenProps = {
  mode: AuthMode;
};

const modeCopy = {
  "sign-in": {
    eyebrow: "coach engine access",
    title: "Welcome back.",
    body: "Sign in to connect handles and review synced profiles.",
    button: "Sign in",
    alternate: "Need an account?",
    alternateHref: "/register",
    alternateLabel: "Create one",
  },
  register: {
    eyebrow: "new profile setup",
    title: "Create your account.",
    body: "Start with auth and profile connections.",
    button: "Create account",
    alternate: "Already registered?",
    alternateHref: "/",
    alternateLabel: "Sign in",
  },
  "forgot-password": {
    eyebrow: "account recovery",
    title: "Reset password.",
    body: "Enter your email to receive a recovery link.",
    button: "Send reset link",
    alternate: "Remembered it?",
    alternateHref: "/",
    alternateLabel: "Back to sign in",
  },
  verify: {
    eyebrow: "identity verification",
    title: "Enter OTP.",
    body: "A 6-digit code has been sent to your email.",
    button: "Verify OTP",
    alternate: "Incorrect email?",
    alternateHref: "/register",
    alternateLabel: "Change email",
  },
} satisfies Record<AuthMode, Record<string, string>>;

export function AuthScreen({ mode: initialMode }: AuthScreenProps) {
  const router = useRouter();
  const [mode, setMode] = useState<AuthMode>(initialMode);
  const copy = modeCopy[mode];
  const [username, setUsername] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [otp, setOtp] = useState("");
  const [message, setMessage] = useState<string | null>(null);
  const [isSubmitting, setIsSubmitting] = useState(false);

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setMessage(null);
    setIsSubmitting(true);

    try {
      if (mode === "register") {
        await apiPost("/auth/register", { username, email, password });
        setMessage("OTP sent! Please check your email.");
        setMode("verify");
      } else if (mode === "verify") {
        const res = await apiPost<{ token: string }>("/auth/verify", { email, code: otp });
        localStorage.setItem("auth_token", res.token);
        router.push("/dashboard");
      } else if (mode === "sign-in") {
        const res = await apiPost<{ token: string }>("/auth/login", { email, password });
        localStorage.setItem("auth_token", res.token);
        router.push("/dashboard");
      } else if (mode === "forgot-password") {
        setMessage("Password reset is not wired yet. Use sign in, register, or OAuth for now.");
      }
    } catch (err) {
      const error = err as Error;
      setMessage(error.message || "An unexpected error occurred");
    } finally {
      setIsSubmitting(false);
    }
  }

  function handleOAuth(provider: OAuthProvider) {
    const redirectUrl = typeof window !== "undefined" ? window.location.origin : "";
    window.location.href = `${apiBaseUrl}/auth/oauth/${provider}?redirect_url=${encodeURIComponent(redirectUrl)}`;
  }

  return (
    <main className="relative min-h-screen overflow-hidden bg-background px-5 py-6 text-foreground">
      <div className="pointer-events-none absolute left-1/2 top-0 h-72 w-72 -translate-x-1/2 rounded-full bg-primary/10 blur-3xl" />
      <div className="pointer-events-none absolute bottom-0 right-0 h-80 w-80 rounded-full bg-tertiary/10 blur-3xl" />

      <header className="relative z-10 mx-auto flex max-w-6xl items-center justify-between">
        <Link href="/" className="font-serif text-2xl font-bold text-primary">CODEPULSE</Link>
      </header>

      <section className="relative z-10 mx-auto grid min-h-[calc(100vh-72px)] max-w-6xl items-center gap-8 py-10 lg:grid-cols-[1fr_440px]">
        <div>
          <div className="mb-5 inline-flex items-center gap-2 rounded-full border border-primary/20 bg-primary/10 px-3 py-1">
            <Sparkles className="h-3.5 w-3.5 text-primary" aria-hidden="true" />
            <span className="font-mono text-[11px] uppercase text-primary">{copy.eyebrow}</span>
          </div>
          <h1 className="max-w-xl text-5xl font-bold leading-tight sm:text-6xl">Custom-built secure auth.</h1>
          <p className="mt-5 max-w-xl text-muted-foreground">Now powered by our Go backend with native JWT, OTP verification, and OAuth2.</p>
        </div>

        <div className="glass-panel rounded-xl p-5 shadow-glow">
          <div className="mb-5 border-b border-white/10 pb-4">
            <p className="font-mono text-[11px] uppercase text-tertiary">{copy.eyebrow}</p>
            <h2 className="mt-2 text-2xl font-semibold">{copy.title}</h2>
            <p className="mt-2 text-sm leading-6 text-muted-foreground">{copy.body}</p>
          </div>

          {mode !== "verify" && mode !== "forgot-password" && (
            <div className="grid gap-2 sm:grid-cols-2">
              <button className="flex h-11 items-center justify-center gap-2 rounded-md border border-white/10 bg-white/[0.03] text-sm font-semibold" onClick={() => handleOAuth("github")}>
                <Github className="h-4 w-4" /> GitHub
              </button>
              <button className="flex h-11 items-center justify-center gap-2 rounded-md border border-white/10 bg-white/[0.03] text-sm font-semibold" onClick={() => handleOAuth("google")}>
                <Mail className="h-4 w-4" /> Google
              </button>
            </div>
          )}

          <form className="mt-5 space-y-4" onSubmit={handleSubmit}>
            {mode === "register" && (
              <label className="block text-sm font-medium">
                Username
                <input className="focus-ring mt-2 h-11 w-full rounded-md border border-white/10 bg-black px-3 font-mono text-sm" type="text" value={username} onChange={(e) => setUsername(e.target.value)} required />
              </label>
            )}

            <label className="block text-sm font-medium">
              Email
              <input className="focus-ring mt-2 h-11 w-full rounded-md border border-white/10 bg-black px-3 font-mono text-sm" type="email" value={email} onChange={(e) => setEmail(e.target.value)} required />
            </label>

            {mode !== "verify" && mode !== "forgot-password" && (
              <label className="block text-sm font-medium">
                Password
                <input className="focus-ring mt-2 h-11 w-full rounded-md border border-white/10 bg-black px-3 font-mono text-sm" type="password" value={password} onChange={(e) => setPassword(e.target.value)} required />
              </label>
            )}

            {mode === "verify" && (
              <label className="block text-sm font-medium">
                OTP Code
                <input className="focus-ring mt-2 h-11 w-full rounded-md border border-white/10 bg-black px-3 font-mono text-center text-xl tracking-[1em]" value={otp} onChange={(e) => setOtp(e.target.value)} maxLength={6} required />
              </label>
            )}

            {message && <p className="rounded-md border border-white/10 bg-white/[0.03] px-3 py-2 text-xs text-muted-foreground">{message}</p>}

            <button className="flex h-11 w-full items-center justify-center gap-2 rounded-md bg-primary px-4 text-sm font-bold text-primary-foreground disabled:opacity-60" type="submit" disabled={isSubmitting}>
              {isSubmitting ? "Working..." : copy.button}
              <ArrowRight className="h-4 w-4" />
            </button>
          </form>

          <div className="mt-5 flex items-center justify-between border-t border-white/10 pt-4 text-sm text-muted-foreground">
            <span>{copy.alternate}</span>
            <Link className="font-semibold text-primary" href={copy.alternateHref}>{copy.alternateLabel}</Link>
          </div>
        </div>
      </section>
    </main>
  );
}
