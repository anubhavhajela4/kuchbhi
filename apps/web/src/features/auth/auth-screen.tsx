"use client";

import Link from "next/link";
import type { CSSProperties, FormEvent } from "react";
import { useState } from "react";
import {
  Activity,
  ArrowRight,
  BarChart3,
  CalendarCheck,
  Eye,
  EyeOff,
  Github,
  KeyRound,
  LockKeyhole,
  Mail,
  ShieldCheck,
  Sparkles,
  Target,
  Trophy,
  Workflow,
} from "lucide-react";
import { apiBaseUrl, apiPost } from "@/lib/api";
import { setPendingRememberMe, storeAuthToken } from "@/lib/auth-session";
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

const modeAccent: Record<AuthMode, string> = {
  "sign-in": "#2fd9f4",
  register: "#ddb7ff",
  "forgot-password": "#ffb454",
  "forgot-verify": "#ffb454",
  "reset-password": "#64f4ac",
  verify: "#64f4ac",
};

const authHighlights: Record<
  AuthMode,
  {
    metric: string;
    label: string;
    title: string;
    detail: string;
  }
> = {
  "sign-in": {
    metric: "92",
    label: "readiness",
    title: "Continue your training loop",
    detail: "Open your synced dashboard, review weak areas, then move to today's plan.",
  },
  register: {
    metric: "3",
    label: "handles",
    title: "Start with the profiles you already use",
    detail: "Connect Codeforces, LeetCode, and CodeChef once. Sync jobs keep the data fresh.",
  },
  verify: {
    metric: "6",
    label: "digit otp",
    title: "Verify before profile sync starts",
    detail: "Email verification protects the account that owns your connected handles.",
  },
  "forgot-password": {
    metric: "60s",
    label: "recovery",
    title: "Recover access without losing history",
    detail: "Reset your password and keep your synced analysis, study plans, and profile stats.",
  },
  "forgot-verify": {
    metric: "OTP",
    label: "mail check",
    title: "Confirm the reset code",
    detail: "The final password change happens only after this code is included.",
  },
  "reset-password": {
    metric: "8+",
    label: "chars",
    title: "Choose a stronger password",
    detail: "Use a mixed password so your profile data and generated plans stay protected.",
  },
};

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
  const [showPassword, setShowPassword] = useState(false);
  const [showNewPassword, setShowNewPassword] = useState(false);
  const [showConfirmPassword, setShowConfirmPassword] = useState(false);
  const [rememberMe, setRememberMe] = useState(false);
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
          remember_me: rememberMe,
        });
        storeAuthToken(res.token, { remember: rememberMe });
        router.push("/dashboard");
      } else if (mode === "sign-in") {
        const res = await apiPost<{ token: string }>("/auth/login", {
          email,
          password,
          remember_me: rememberMe,
        });
        storeAuthToken(res.token, { remember: rememberMe });
        router.push("/dashboard");
      } else if (mode === "forgot-password") {
        await apiPost("/auth/forgot-password", { email });
        setSuccess("Reset code sent! Check your email.");
        setOtp("");
        setMode("forgot-verify");
      } else if (mode === "forgot-verify") {
        // Just validate the OTP locally; the real check happens on reset.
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
    setPendingRememberMe(rememberMe);
    const redirectUrl = typeof window !== "undefined" ? window.location.origin : "";
    const params = new URLSearchParams({
      redirect_url: redirectUrl,
      remember_me: rememberMe ? "true" : "false",
    });
    window.location.href = `${apiBaseUrl}/auth/oauth/${provider}?${params.toString()}`;
  }

  function handleAlternate() {
    if (copy.alternateMode) {
      setMessage(null);
      setMode(copy.alternateMode);
    }
  }

  const accent = modeAccent[mode];
  const highlight = authHighlights[mode];

  return (
    <main className="relative min-h-screen overflow-hidden bg-background px-5 py-6 text-foreground">
      <div className="auth-grid-bg pointer-events-none absolute inset-0 opacity-70" />

      <header className="relative z-10 mx-auto flex max-w-6xl items-center justify-between">
        <Link href="/" className="font-serif text-2xl font-bold text-primary">
          CODEPULSE
        </Link>
        <Link
          className="hidden rounded-md border border-white/10 bg-white/[0.03] px-3 py-2 text-xs font-semibold text-muted-foreground transition hover:border-primary/30 hover:text-primary sm:inline-flex"
          href="/register"
        >
          Start free
        </Link>
      </header>

      <section className="relative z-10 mx-auto grid min-h-[calc(100vh-72px)] max-w-6xl items-center gap-8 py-8 lg:grid-cols-[minmax(0,1fr)_430px]">
        <LandingStory mode={mode} />

        <div
          className={`auth-card-${modeClass(mode)} glass-panel rounded-xl p-5 shadow-glow`}
          style={{ boxShadow: `0 24px 80px rgba(0,0,0,0.35), inset 0 3px 0 ${accent}` }}
        >
          <AuthModeVisual accent={accent} highlight={highlight} mode={mode} />

          <div className="mb-5 mt-5 border-b border-white/10 pb-4">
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
                className="flex h-11 items-center justify-center gap-2 rounded-md border border-white/10 bg-white/[0.03] text-sm font-semibold transition hover:border-white/25 hover:bg-white/[0.06]"
                onClick={() => handleOAuth("github")}
                type="button"
              >
                <Github className="h-4 w-4" /> GitHub
              </button>
              <button
                className="flex h-11 items-center justify-center gap-2 rounded-md border border-white/10 bg-white/[0.03] text-sm font-semibold transition hover:border-white/25 hover:bg-white/[0.06]"
                onClick={() => handleOAuth("google")}
                type="button"
              >
                <Mail className="h-4 w-4" /> Google
              </button>
            </div>
          )}

          <form className="mt-5 space-y-4" onSubmit={handleSubmit}>
            {/* Username - register only */}
            {mode === "register" && (
              <label className="block text-sm font-medium">
                Username
                <input
                  className="focus-ring mt-2 h-11 w-full rounded-md border border-white/10 bg-black/70 px-3 font-mono text-sm"
                  type="text"
                  value={username}
                  onChange={(e) => setUsername(e.target.value)}
                  required
                />
              </label>
            )}

            {/* Email - most modes */}
            {(mode === "sign-in" ||
              mode === "register" ||
              mode === "verify" ||
              mode === "forgot-password") && (
              <label className="block text-sm font-medium">
                Email
                <input
                  className="focus-ring mt-2 h-11 w-full rounded-md border border-white/10 bg-black/70 px-3 font-mono text-sm"
                  type="email"
                  value={email}
                  onChange={(e) => setEmail(e.target.value)}
                  required
                />
              </label>
            )}

            {/* Password - sign-in and register */}
            {(mode === "sign-in" || mode === "register") && (
              <PasswordField
                label="Password"
                onChange={setPassword}
                show={showPassword}
                toggleShow={() => setShowPassword((value) => !value)}
                value={password}
              />
            )}

            {(mode === "sign-in" || mode === "register" || mode === "verify") && (
              <div className="flex items-center justify-between gap-3 text-xs">
                <label
                  className="inline-flex cursor-pointer items-center gap-2 text-muted-foreground transition hover:text-primary"
                  title="Keep this browser signed in for 30 days"
                >
                  <input
                    checked={rememberMe}
                    className="h-3.5 w-3.5 rounded border-white/20 bg-black accent-primary"
                    onChange={(event) => setRememberMe(event.target.checked)}
                    type="checkbox"
                  />
                  Remember me
                </label>
                {mode === "sign-in" ? (
                  <button
                    type="button"
                    className="text-primary hover:underline"
                    onClick={() => {
                      setMessage(null);
                      setMode("forgot-password");
                    }}
                  >
                    Forgot password?
                  </button>
                ) : null}
              </div>
            )}

            {/* OTP - registration verify + forgot-verify */}
            {(mode === "verify" || mode === "forgot-verify") && (
              <label className="block text-sm font-medium">
                {mode === "forgot-verify" ? "Reset Code" : "OTP Code"}
                <input
                  className="focus-ring mt-2 h-12 w-full rounded-md border border-white/10 bg-black/70 px-3 font-mono text-center text-xl tracking-[0.85em]"
                  value={otp}
                  onChange={(e) => setOtp(e.target.value.replace(/\D/g, ""))}
                  maxLength={6}
                  required
                  autoComplete="one-time-code"
                  inputMode="numeric"
                />
              </label>
            )}

            {/* New password - reset-password */}
            {mode === "reset-password" && (
              <>
                <PasswordField
                  label="New Password"
                  minLength={8}
                  onChange={setNewPassword}
                  show={showNewPassword}
                  toggleShow={() => setShowNewPassword((value) => !value)}
                  value={newPassword}
                />
                <PasswordField
                  label="Confirm Password"
                  minLength={8}
                  onChange={setConfirmPassword}
                  show={showConfirmPassword}
                  toggleShow={() => setShowConfirmPassword((value) => !value)}
                  value={confirmPassword}
                />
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
              className="flex h-11 w-full items-center justify-center gap-2 rounded-md bg-primary px-4 text-sm font-bold text-primary-foreground shadow-glow transition hover:-translate-y-0.5 disabled:translate-y-0 disabled:opacity-60"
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

function LandingStory({ mode }: { mode: AuthMode }) {
  return (
    <div className="auth-landing-reveal">
      <div className="inline-flex items-center gap-2 rounded-full border border-primary/20 bg-primary/10 px-3 py-1">
        <Sparkles className="h-3.5 w-3.5 text-primary" aria-hidden="true" />
        <span className="font-mono text-[11px] uppercase text-primary">
          daily cp intelligence
        </span>
      </div>
      <h1 className="mt-5 max-w-2xl text-5xl font-black leading-[0.98] tracking-tight sm:text-6xl">
        Your coding profiles, turned into a daily training command center.
      </h1>
      <p className="mt-5 max-w-2xl text-base leading-8 text-muted-foreground">
        CodePulse syncs Codeforces, LeetCode, and CodeChef, then converts raw submissions into analysis, profile cards, and a daily study plan that tells you exactly what to solve next.
      </p>

      <div className="mt-6 grid max-w-2xl gap-3 sm:grid-cols-3">
        <LandingMetric icon={Activity} label="30d rhythm" value="18 active days" />
        <LandingMetric icon={Target} label="focus topic" value="graphs" />
        <LandingMetric icon={Trophy} label="rating trend" value="+124" />
      </div>

      <div className="mt-6 grid max-w-3xl gap-4 lg:grid-cols-[1fr_0.72fr]">
        <LandingChart activeMode={mode} />
        <LandingPipeline />
      </div>
    </div>
  );
}

function LandingMetric({
  icon: Icon,
  label,
  value,
}: {
  icon: typeof Activity;
  label: string;
  value: string;
}) {
  return (
    <div className="rounded-lg border border-white/10 bg-black/30 p-3">
      <div className="flex items-center gap-2 text-primary">
        <Icon className="h-4 w-4" aria-hidden="true" />
        <p className="font-mono text-[10px] uppercase">{label}</p>
      </div>
      <LockedPreviewValue className="mt-2 text-sm font-semibold" value={value} />
    </div>
  );
}

function LandingChart({ activeMode }: { activeMode: AuthMode }) {
  const color = modeAccent[activeMode];
  const bars = [36, 52, 41, 74, 66, 88, 78];

  return (
    <div className="auth-chart-card rounded-xl border border-white/10 bg-black/35 p-4">
      <div className="flex items-start justify-between gap-3">
        <div>
          <p className="font-mono text-[10px] uppercase text-tertiary">analysis preview</p>
          <h2 className="mt-1 text-lg font-semibold">Weakness to plan pipeline</h2>
        </div>
        <span className="rounded-full border border-white/10 bg-white/[0.04] px-2 py-1 font-mono text-[10px] uppercase text-muted-foreground">
          live sync
        </span>
      </div>

      <div className="relative mt-5">
        <div className="flex h-36 select-none items-end gap-3 blur-[2px] opacity-40">
          {bars.map((height, index) => (
            <div className="flex min-w-0 flex-1 flex-col items-center gap-2" key={height + index}>
              <div className="relative h-32 w-full rounded-t-md bg-white/[0.04]">
                <div
                  className="auth-chart-bar absolute bottom-0 w-full rounded-t-md"
                  style={{
                    animationDelay: `${index * 90}ms`,
                    backgroundColor: index === 5 ? "#64f4ac" : color,
                    height: `${height}%`,
                  }}
                />
              </div>
              <span className="font-mono text-[9px] text-muted-foreground">D{index + 1}</span>
            </div>
          ))}
        </div>
        <LockedPreviewOverlay />
      </div>

      <div className="mt-4 grid grid-cols-3 gap-2">
        <MiniSignal label="graphs" value="weak" tone="#ffb454" />
        <MiniSignal label="dp" value="mid" tone="#ddb7ff" />
        <MiniSignal label="greedy" value="strong" tone="#64f4ac" />
      </div>
    </div>
  );
}

function MiniSignal({ label, tone, value }: { label: string; tone: string; value: string }) {
  return (
    <div className="rounded-md border border-white/10 bg-white/[0.03] p-2">
      <p className="font-mono text-[9px] uppercase text-muted-foreground">{label}</p>
      <LockedPreviewValue
        className="mt-1 text-sm font-semibold capitalize"
        style={{ color: tone }}
        value={value}
      />
    </div>
  );
}

function LockedPreviewValue({
  className = "",
  style,
  value,
}: {
  className?: string;
  style?: CSSProperties;
  value: string;
}) {
  return (
    <span
      className={`group/locked relative inline-flex w-fit items-center justify-center ${className}`}
      title="Sign up to know yours"
    >
      <span aria-hidden="true" className="select-none blur-[3px] opacity-35" style={style}>
        {value}
      </span>
      <span className="pointer-events-none absolute left-1/2 top-1/2 inline-flex h-5 w-5 -translate-x-1/2 -translate-y-1/2 items-center justify-center rounded-full border border-white/15 bg-black/35 text-white/70 shadow-sm backdrop-blur-sm transition group-hover/locked:border-primary/50 group-hover/locked:text-primary">
        <LockKeyhole className="h-3 w-3" aria-hidden="true" />
      </span>
      <span className="pointer-events-none absolute -top-8 left-1/2 z-20 whitespace-nowrap rounded-md border border-white/10 bg-black/90 px-2 py-1 text-[10px] font-semibold text-white opacity-0 shadow-lg transition group-hover/locked:opacity-100">
        Sign up to know yours
      </span>
      <span className="sr-only">Sign up to know yours</span>
    </span>
  );
}

function LockedPreviewOverlay() {
  return (
    <div
      className="group/locked absolute inset-0 z-10 flex items-center justify-center rounded-lg bg-black/5"
      title="Sign up to know yours"
    >
      <span className="inline-flex h-9 w-9 items-center justify-center rounded-full border border-white/15 bg-black/35 text-white/75 shadow-sm backdrop-blur-sm transition group-hover/locked:border-primary/50 group-hover/locked:text-primary">
        <LockKeyhole className="h-4 w-4" aria-hidden="true" />
      </span>
      <span className="pointer-events-none absolute left-1/2 top-1/2 mt-8 -translate-x-1/2 whitespace-nowrap rounded-md border border-white/10 bg-black/90 px-2 py-1 text-[10px] font-semibold text-white opacity-0 shadow-lg transition group-hover/locked:opacity-100">
        Sign up to know yours
      </span>
      <span className="sr-only">Sign up to know yours</span>
    </div>
  );
}

function LandingPipeline() {
  const steps = [
    { icon: Workflow, label: "Sync", text: "Pull latest public solves" },
    { icon: BarChart3, label: "Analyze", text: "Compare level vs expected topics" },
    { icon: CalendarCheck, label: "Plan", text: "Pick three useful problems" },
  ];

  return (
    <div className="rounded-xl border border-white/10 bg-black/30 p-4">
      <p className="font-mono text-[10px] uppercase text-tertiary">what opens after login</p>
      <div className="mt-4 grid gap-3">
        {steps.map((step, index) => {
          const Icon = step.icon;
          return (
            <div className="flex items-start gap-3 rounded-lg border border-white/10 bg-white/[0.03] p-3" key={step.label}>
              <div className="flex h-9 w-9 shrink-0 items-center justify-center rounded-md bg-primary/10 text-primary">
                <Icon className="h-4 w-4" aria-hidden="true" />
              </div>
              <div>
                <p className="text-sm font-semibold">{index + 1}. {step.label}</p>
                <p className="mt-1 text-xs leading-5 text-muted-foreground">{step.text}</p>
              </div>
            </div>
          );
        })}
      </div>
    </div>
  );
}

function AuthModeVisual({
  accent,
  highlight,
  mode,
}: {
  accent: string;
  highlight: {
    metric: string;
    label: string;
    title: string;
    detail: string;
  };
  mode: AuthMode;
}) {
  const Icon =
    mode === "sign-in"
      ? LockKeyhole
      : mode === "register"
        ? Sparkles
        : mode === "verify" || mode === "forgot-verify"
          ? KeyRound
          : mode === "reset-password"
            ? ShieldCheck
            : Mail;

  return (
    <div className="auth-mode-panel rounded-xl border border-white/10 bg-black/35 p-4" style={{ borderColor: `${accent}44` }}>
      <div className="flex items-start justify-between gap-4">
        <div className="flex items-start gap-3">
          <div className="flex h-11 w-11 shrink-0 items-center justify-center rounded-lg border border-white/10 bg-white/[0.04]" style={{ color: accent }}>
            <Icon className="h-5 w-5" aria-hidden="true" />
          </div>
          <div>
            <p className="font-mono text-[10px] uppercase text-muted-foreground">{highlight.label}</p>
            <h3 className="mt-1 text-sm font-semibold">{highlight.title}</h3>
          </div>
        </div>
        <LockedPreviewValue
          className="text-3xl font-black leading-none"
          style={{ color: accent }}
          value={highlight.metric}
        />
      </div>
      <p className="mt-3 text-xs leading-5 text-muted-foreground">{highlight.detail}</p>
    </div>
  );
}

function PasswordField({
  label,
  minLength,
  onChange,
  show,
  toggleShow,
  value,
}: {
  label: string;
  minLength?: number;
  onChange: (value: string) => void;
  show: boolean;
  toggleShow: () => void;
  value: string;
}) {
  return (
    <label className="block text-sm font-medium">
      {label}
      <span className="relative mt-2 block">
        <input
          className="focus-ring h-11 w-full rounded-md border border-white/10 bg-black/70 px-3 pr-11 font-mono text-sm"
          minLength={minLength}
          type={show ? "text" : "password"}
          value={value}
          onChange={(event) => onChange(event.target.value)}
          required
        />
        <button
          aria-label={show ? `Hide ${label.toLowerCase()}` : `Show ${label.toLowerCase()}`}
          className="absolute right-2 top-1/2 flex h-8 w-8 -translate-y-1/2 items-center justify-center rounded-md text-muted-foreground transition hover:bg-white/[0.05] hover:text-primary"
          onClick={toggleShow}
          type="button"
        >
          {show ? <EyeOff className="h-4 w-4" /> : <Eye className="h-4 w-4" />}
        </button>
      </span>
    </label>
  );
}

function modeClass(mode: AuthMode) {
  return mode.replace(/[^a-z0-9]+/g, "-");
}
