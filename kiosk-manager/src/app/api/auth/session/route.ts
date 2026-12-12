import { NextRequest, NextResponse } from 'next/server';
import { jwtVerify } from 'jose';

const JWT_SECRET = new TextEncoder().encode(process.env.JWT_SECRET || 'kiosk-manager-secret-key-change-in-production');

export async function GET(request: NextRequest) {
  try {
    // Check for session cookie
    const sessionCookie = request.cookies.get('session');
    
    if (!sessionCookie) {
      return NextResponse.json({ isLoggedIn: false });
    }

    // Verify JWT token
    try {
      const { payload } = await jwtVerify(sessionCookie.value, JWT_SECRET);
      return NextResponse.json({ 
        isLoggedIn: true,
        username: payload.username || null
      });
    } catch (error) {
      // Invalid token
      return NextResponse.json({ isLoggedIn: false });
    }
  } catch (error) {
    console.error('Session check error:', error);
    return NextResponse.json({ isLoggedIn: false });
  }
}
