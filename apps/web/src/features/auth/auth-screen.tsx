"use client";

import Link from "next/link";
import type { FormEvent } from "react";
import { useState } from "react";
import { ArrowRight, Github, Mail, Sparkles } from "lucide-react";
import { apiBaseUrl, apiPost } from "@/lib/api";
import { useRouter } from "next/navigation";

type AuthMode =
  | "sign-in"
  | "register"
  | "forgot-password"
  | "forgot-verify"
  | "reset-password"
  | "verify";
type OAuthProvider = "github" | "google";

type AuthScreenProps = {
  mode: AuthMode;
};

const modeCopy: Record<
  AuthMode,
  {
    eyebrow: string;
    title: string;
    body: string;
    button: string;
    alternate: string;
    alternateLabel: string;
    alternateHref?: string;
    alternateMode?: AuthMode;
  }
> = {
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
    title: "Forgot password?",
    body: "Enter your email and we'll send you a 6-digit reset code.",
    button: "Send reset code",
    alternate: "Remembered it?",
    alternateMode: "sign-in",
    alternateLabel: "Back to sign in",
  },
  "forgot-verify": {
    eyebrow: "account recovery",
    title: "Enter reset code.",
    body: "A 6-digit code has been sent to your email.",
    button: "Verify code",
    alternate: "Wrong email?",
    alternateMode: "forgot-password",
    alternateLabel: "Try again",
  },
  "reset-password": {
    eyebrow: "account recovery",
    title: "Set new password.",
    body: "Choose a strong password for your account.",
    button: "Update password",
    alternate: "Back to sign in?",
    alternateMode: "sign-in",
    alternateLabel: "Sign in",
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
};

// Modes where OAuth buttons should be hidden
const hideOAuth = new Set<AuthMode>([
  "verify",
  "forgot-password",
  "forgot-verify",
  "reset-password",
]);

function validatePassword(pass: string): string | null {
  if (pass.length < 8) return "Password must be at least 8 characters.";
  if (!/[A-Z]/.test(pass)) return "Password must contain an uppercase letter.";
  if (!/[a-z]/.test(pass)) return "Password must contain a lowercase letter.";
  if (!/[0-9]/.test(pass)) return "Password must contain a number.";
  if (!/[^A-Za-z0-9]/.test(pass)) return "Password must contain a special character.";
  return null;
}

export function AuthScreen({ mode: initialMode }: AuthScreenProps) {
  const router = useRouter();
  const [mode, setMode] = useState<AuthMode>(initialMode);
  const copy = modeCopy[mode];

  const [username, setUsername] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [newPassword, setNewPassword] = useState("");
  const [confirmPassword, setConfirmPassword] = useState("");
  const [otp, setOtp] = useState("");
  const [message, setMessage] = useState<string | null>(null);
  const [messageType, setMessageType] = useState<"error" | "success">("error");
  const [isSubmitting, setIsSubmitting] = useState(false);

  function setSuccess(msg: string) {
    setMessageType("success");
    setMessage(msg);
  }

  function setError(msg: string) {
    setMessageType("error");
    setMessage(msg);
  }

  function extractErrorMessage(err: unknown): string {
    const raw = (err as Error)?.message ?? "An unexpected error occurred";
    const jsonStart = raw.lastIndexOf("{");
    if (jsonStart !== -1) {
      try {
        const parsed = JSON.parse(raw.slice(jsonStart)) as { error?: string };
        if (parsed.error) return parsed.error;
      } catch {
        // fall through
      }
    }
    return raw;
  }

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setMessage(null);
    setIsSubmitting(true);

    try {
      if (mode === "register") {
        const pwdError = validatePassword(password);
        if (pwdError) {
          setError(pwdError);
          setIsSubmitting(false);
          return;
        }
        await apiPost("/auth/register", { username, email, password });
        setSuccess("OTP sent! Please check your email.");
        setMode("verify");
      } else if (mode === "verify") {
        const res = await apiPost<{ token: string }>("/auth/verify", {
          email,
          code: otp,
        });
        localStorage.setItem("auth_token", res.token);
        router.push("/dashboard");
      } else if (mode === "sign-in") {
        const res = await apiPost<{ token: string }>("/auth/login", {
          email,
          password,
        });
        localStorage.setItem("auth_token", res.token);
        router.push("/dashboard");
      } else if (mode === "forgot-password") {
        await apiPost("/auth/forgot-password", { email });
        setSuccess("Reset code sent! Check your email.");
        setOtp("");
        setMode("forgot-verify");
      } else if (mode === "forgot-verify") {
        // Just validate the OTP locally — the real check happens on reset
        if (otp.length !== 6) {
          setError("Please enter the full 6-digit code.");
          return;
        }
        setSuccess("Code accepted. Choose your new password.");
        setMode("reset-password");
      } else if (mode === "reset-password") {
        if (newPassword !== confirmPassword) {
          setError("Passwords do not match.");
          setIsSubmitting(false);
          return;
        }
        const pwdError = validatePassword(newPassword);
        if (pwdError) {
          setError(pwdError);
          setIsSubmitting(false);
          return;
        }
        await apiPost("/auth/reset-password", {
          email,
          code: otp,
          new_password: newPassword,
        });
        setSuccess("Password updated! You can now sign in.");
        // Short delay then redirect to sign-in
        setTimeout(() => {
          setMode("sign-in");
          setMessage(null);
          setOtp("");
          setNewPassword("");
          setConfirmPassword("");
        }, 2000);
      }
    } catch (err) {
      setError(extractErrorMessage(err));
    } finally {
      setIsSubmitting(false);
    }
  }

  function handleOAuth(provider: OAuthProvider) {
    const redirectUrl = typeof window !== "undefined" ? window.location.origin : "";
    window.location.href = `${apiBaseUrl}/auth/oauth/${provider}?redirect_url=${encodeURIComponent(redirectUrl)}`;
  }

  function handleAlternate() {
    if (copy.alternateMode) {
      setMessage(null);
      setMode(copy.alternateMode);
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
      </header>

      <section className="relative z-10 mx-auto grid min-h-[calc(100vh-72px)] max-w-6xl items-center gap-8 py-10 lg:grid-cols-[1fr_440px]">
        <div>
          <div className="mb-5 inline-flex items-center gap-2 rounded-full border border-primary/20 bg-primary/10 px-3 py-1">
            <Sparkles className="h-3.5 w-3.5 text-primary" aria-hidden="true" />
            <span className="font-mono text-[11px] uppercase text-primary">
              {copy.eyebrow}
            </span>
          </div>
          <h1 className="max-w-xl text-5xl font-bold leading-tight sm:text-6xl">
            Custom-built secure auth.
          </h1>
          <p className="mt-5 max-w-xl text-muted-foreground">
            Now powered by our Go backend with native JWT, OTP verification, and
            OAuth2.
          </p>
        </div>

        <div className="glass-panel rounded-xl p-5 shadow-glow">
          <div className="mb-5 border-b border-white/10 pb-4">
            <p className="font-mono text-[11px] uppercase text-tertiary">
              {copy.eyebrow}
            </p>
            <h2 className="mt-2 text-2xl font-semibold">{copy.title}</h2>
            <p className="mt-2 text-sm leading-6 text-muted-foreground">
              {copy.body}
            </p>
          </div>

          {!hideOAuth.has(mode) && (
            <div className="grid gap-2 sm:grid-cols-2">
              <button
                className="flex h-11 items-center justify-center gap-2 rounded-md border border-white/10 bg-white/[0.03] text-sm font-semibold"
                onClick={() => handleOAuth("github")}
              >
                <Github className="h-4 w-4" /> GitHub
              </button>
              <button
                className="flex h-11 items-center justify-center gap-2 rounded-md border border-white/10 bg-white/[0.03] text-sm font-semibold"
                onClick={() => handleOAuth("google")}
              >
                <Mail className="h-4 w-4" /> Google
              </button>
            </div>
          )}

          <form className="mt-5 space-y-4" onSubmit={handleSubmit}>
            {/* Username — register only */}
            {mode === "register" && (
              <label className="block text-sm font-medium">
                Username
                <input
                  className="focus-ring mt-2 h-11 w-full rounded-md border border-white/10 bg-black px-3 font-mono text-sm"
                  type="text"
                  value={username}
                  onChange={(e) => setUsername(e.target.value)}
                  required
                />
              </label>
            )}

            {/* Email — most modes */}
            {(mode === "sign-in" ||
              mode === "register" ||
              mode === "verify" ||
              mode === "forgot-password") && (
              <label className="block text-sm font-medium">
                Email
                <input
                  className="focus-ring mt-2 h-11 w-full rounded-md border border-white/10 bg-black px-3 font-mono text-sm"
                  type="email"
                  value={email}
                  onChange={(e) => setEmail(e.target.value)}
                  required
                />
              </label>
            )}

            {/* Password — sign-in and register */}
            {(mode === "sign-in" || mode === "register") && (
              <label className="block text-sm font-medium">
                Password
                <input
                  className="focus-ring mt-2 h-11 w-full rounded-md border border-white/10 bg-black px-3 font-mono text-sm"
                  type="password"
                  value={password}
                  onChange={(e) => setPassword(e.target.value)}
                  required
                />
              </label>
            )}

            {/* Forgot password link — sign-in only */}
            {mode === "sign-in" && (
              <div className="flex justify-end">
                <button
                  type="button"
                  className="text-xs text-primary hover:underline"
                  onClick={() => {
                    setMessage(null);
                    setMode("forgot-password");
                  }}
                >
                  Forgot password?
                </button>
              </div>
            )}

            {/* OTP — registration verify + forgot-verify */}
            {(mode === "verify" || mode === "forgot-verify") && (
              <label className="block text-sm font-medium">
                {mode === "forgot-verify" ? "Reset Code" : "OTP Code"}
                <input
                  className="focus-ring mt-2 h-11 w-full rounded-md border border-white/10 bg-black px-3 font-mono text-center text-xl tracking-[1em]"
                  value={otp}
                  onChange={(e) => setOtp(e.target.value)}
                  maxLength={6}
                  required
                  autoComplete="one-time-code"
                  inputMode="numeric"
                />
              </label>
            )}

            {/* New password — reset-password */}
            {mode === "reset-password" && (
              <>
                <label className="block text-sm font-medium">
                  New Password
                  <input
                    className="focus-ring mt-2 h-11 w-full rounded-md border border-white/10 bg-black px-3 font-mono text-sm"
                    type="password"
                    value={newPassword}
                    onChange={(e) => setNewPassword(e.target.value)}
                    minLength={8}
                    required
                  />
                </label>
                <label className="block text-sm font-medium">
                  Confirm Password
                  <input
                    className="focus-ring mt-2 h-11 w-full rounded-md border border-white/10 bg-black px-3 font-mono text-sm"
                    type="password"
                    value={confirmPassword}
                    onChange={(e) => setConfirmPassword(e.target.value)}
                    minLength={8}
                    required
                  />
                </label>
              </>
            )}

            {message && (
              <p
                className={`rounded-md border px-3 py-2 text-xs ${
                  messageType === "error"
                    ? "border-red-500/30 bg-red-500/10 text-red-400"
                    : "border-green-500/30 bg-green-500/10 text-green-400"
                }`}
              >
                {message}
              </p>
            )}

            <button
              className="flex h-11 w-full items-center justify-center gap-2 rounded-md bg-primary px-4 text-sm font-bold text-primary-foreground disabled:opacity-60"
              type="submit"
              disabled={isSubmitting}
            >
              {isSubmitting ? "Working..." : copy.button}
              <ArrowRight className="h-4 w-4" />
            </button>
          </form>

          <div className="mt-5 flex items-center justify-between border-t border-white/10 pt-4 text-sm text-muted-foreground">
            <span>{copy.alternate}</span>
            {copy.alternateMode ? (
              <button
                type="button"
                className="font-semibold text-primary hover:underline"
                onClick={handleAlternate}
              >
                {copy.alternateLabel}
              </button>
            ) : (
              <Link
                className="font-semibold text-primary"
                href={copy.alternateHref ?? "/"}
              >
                {copy.alternateLabel}
              </Link>
            )}
          </div>
        </div>
      </section>
    </main>
  );
}
