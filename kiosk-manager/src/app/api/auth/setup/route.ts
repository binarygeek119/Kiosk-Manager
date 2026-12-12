import { NextRequest, NextResponse } from 'next/server';
import { hashPassword, saveCredentials, isAuthConfigured } from '@/lib/auth/storage';

export async function POST(request: NextRequest) {
  try {
    // Check if auth is already configured
    if (isAuthConfigured()) {
      return NextResponse.json(
        { error: 'Authentication is already configured' },
        { status: 400 }
      );
    }

    const { username, password } = await request.json();

    // Validation
    if (!username || typeof username !== 'string') {
      return NextResponse.json(
        { error: 'Username is required' },
        { status: 400 }
      );
    }

    if (!password || typeof password !== 'string') {
      return NextResponse.json(
        { error: 'Password is required' },
        { status: 400 }
      );
    }

    if (username.length < 3) {
      return NextResponse.json(
        { error: 'Username must be at least 3 characters' },
        { status: 400 }
      );
    }

    if (password.length < 8) {
      return NextResponse.json(
        { error: 'Password must be at least 8 characters' },
        { status: 400 }
      );
    }

    // Hash password and save credentials
    const passwordHash = await hashPassword(password);
    await saveCredentials(username, passwordHash);

    // Set auth-configured cookie so middleware can check without database access
    const response = NextResponse.json(
      { message: 'Authentication configured successfully' },
      { status: 201 }
    );
    response.cookies.set('auth-configured', 'true', {
      httpOnly: true,
      secure: false, // HTTP only - no HTTPS required
      sameSite: 'lax',
      maxAge: 60 * 60 * 24 * 365, // 1 year
      path: '/',
    });

    return response;
  } catch (error) {
    console.error('Setup error:', error);
    return NextResponse.json(
      { error: 'Failed to configure authentication' },
      { status: 500 }
    );
  }
}
