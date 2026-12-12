import type { Metadata } from 'next';

export const metadata: Metadata = {
  title: 'Login - Kiosk Manager',
  description: 'Sign in to Kiosk Manager',
};

export default function LoginLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return <>{children}</>;
}
