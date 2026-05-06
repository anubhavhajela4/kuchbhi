import type { Metadata } from "next";
import "./globals.css";

export const metadata: Metadata = {
  title: "CP Journey Analyzer",
  description: "Backend-driven competitive programming analytics and planning.",
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html lang="en">
      <body>{children}</body>
    </html>
  );
}
