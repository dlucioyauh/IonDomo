import Link from "next/link";
import "./globals.css";

export default function RootLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <html lang="pt-BR">
      <body>
        <nav className="bg-gray-800 text-white p-4">
          <div className="container mx-auto flex gap-4">
            <Link href="/" className="hover:text-blue-300">
              Dashboard
            </Link>
            <Link href="/rank" className="hover:text-blue-300">
              IonForge
            </Link>
            <Link href="/bible" className="hover:text-blue-300">
              Bible Unlock
            </Link>
          </div>
        </nav>
        <main className="container mx-auto">{children}</main>
      </body>
    </html>
  );
}
