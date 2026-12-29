import ErrorBoundary from "@/components/ErrorBoundary";
import type { Metadata } from "next";
import Link from "next/link";
import { Geist, Geist_Mono } from "next/font/google";
import "./globals.css";

const geistSans = Geist({ variable: "--font-geist-sans", subsets: ["latin"] });
const geistMono = Geist_Mono({ variable: "--font-geist-mono", subsets: ["latin"] });

export const metadata: Metadata = {
  title: "IonDomo",
  description: "Bem-estar digital para famílias",
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html
      lang="pt-BR"
      className={`${geistSans.variable} ${geistMono.variable} h-full antialiased`}
    >
      <body className="min-h-full flex flex-col">
        <ErrorBoundary>
          <nav className="flex gap-4 border-b border-slate-800 bg-slate-900 px-4 py-2 text-sm text-slate-300">
            <Link href="/" className="hover:text-white">Dashboard</Link>
            <Link href="/rank" className="hover:text-white">IonForge</Link>
            <Link href="/bible" className="hover:text-white">Bíblia</Link>
            <Link href="/pair" className="hover:text-white">Parear</Link>
          </nav>
          {children}
        </ErrorBoundary>
      </body>
    </html>
  );
}
