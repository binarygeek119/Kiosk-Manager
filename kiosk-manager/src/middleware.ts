import { NextResponse } from 'next/server';
import type { NextRequest } from 'next/server';
import { jwtVerify } from 'jose';

const JWT_SECRET = new TextEncoder().encode(process.env.JWT_SECRET || 'kiosk-manager-secret-key-change-in-production');

export async function middleware(request: NextRequest) {
  // Skip auth for login, setup, API auth routes, and static assets
  if (
    request.nextUrl.pathname === '/login' ||
    request.nextUrl.pathname === '/setup' ||
    request.nextUrl.pathname.startsWith('/api/auth') ||
    request.nextUrl.pathname.startsWith('/_next') ||
    request.nextUrl.pathname.startsWith('/favicon')
  ) {
    return NextResponse.next();
  }

  // Check for session cookie
  const sessionCookie = request.cookies.get('session');
  
  if (sessionCookie) {
    // Verify JWT token
    try {
      await jwtVerify(sessionCookie.value, JWT_SECRET);
      // Token is valid, allow access
      return NextResponse.next();
    } catch (error) {
      // Invalid token, clear cookie and redirect to login
      const response = NextResponse.redirect(new URL('/login', request.url));
      response.cookies.set('session', '', { maxAge: 0 });
      return response;
    }
  }

  // No valid session - check if auth is configured using cookie
  const authConfigured = request.cookies.get('auth-configured');
  
  if (authConfigured?.value === 'true') {
    // Auth is configured but no valid session - redirect to login
    return NextResponse.redirect(new URL('/login', request.url));
  }
  
  // Auth is not configured - redirect to setup
  return NextResponse.redirect(new URL('/setup', request.url));
}

export const config = {
  matcher: ['/((?!_next/static|_next/image|favicon.ico).*)'],
};
