import type { Metadata } from "next";
import "./globals.css";
import { ThemeProvider } from "@/components/theme-provider";
import { TooltipProvider } from "@/components/ui/tooltip";

export const metadata: Metadata = {
  title: {
    default: "BlogRing — Distributed Systems Research Blog",
    template: "%s | BlogRing",
  },
  description:
    "Deep-dive engineering articles on distributed systems, consensus algorithms, storage engines, and high-performance computing.",
  keywords: [
    "distributed systems",
    "consensus",
    "Raft",
    "Paxos",
    "storage engines",
    "systems engineering",
    "Go",
    "Rust",
  ],
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html lang="en" suppressHydrationWarning>
      <body className="antialiased min-h-screen">
        <ThemeProvider
          attribute="class"
          defaultTheme="dark"
          enableSystem
          disableTransitionOnChange
        >
          <TooltipProvider>{children}</TooltipProvider>
        </ThemeProvider>
      </body>
    </html>
  );
}
