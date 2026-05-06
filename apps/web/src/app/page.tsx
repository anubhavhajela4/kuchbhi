import Link from "next/link";

export default function HomePage() {
  return (
    <main className="mx-auto flex min-h-screen w-full max-w-5xl flex-col justify-center gap-8 px-6 py-12">
      <section className="max-w-3xl">
        <p className="text-sm font-semibold uppercase tracking-wide text-primary">
          CP Journey Analyzer
        </p>
        <h1 className="mt-4 text-4xl font-semibold tracking-normal text-foreground sm:text-5xl">
          Competitive programming analytics powered by a real backend.
        </h1>
        <p className="mt-5 max-w-2xl text-base leading-7 text-muted-foreground">
          Connect Codeforces, LeetCode, and CodeChef profiles, analyze progress,
          and generate daily practice plans from normalized profile data.
        </p>
      </section>

      <div className="flex flex-wrap gap-3">
        <Link
          href="/dashboard"
          className="inline-flex h-11 items-center rounded-md bg-primary px-5 text-sm font-medium text-primary-foreground"
        >
          Open dashboard shell
        </Link>
        <a
          href="https://github.com/anubhavhajela4/kuchbhi"
          className="inline-flex h-11 items-center rounded-md border border-border px-5 text-sm font-medium"
        >
          View repository
        </a>
      </div>
    </main>
  );
}
