import { NextRequest, NextResponse } from 'next/server';
import { verifyCredentials } from '@/lib/auth/storage';

export async function POST(request: NextRequest) {
  try {
    // Get the Authorization header (Basic Auth format)
    const authHeader = request.headers.get('authorization');
    
    if (!authHeader || !authHeader.startsWith('Basic ')) {
      return NextResponse.json(
        { error: 'No authorization header provided' },
        { status: 401 }
      );
    }

    // Decode the Basic Auth token
    try {
      const base64Credentials = authHeader.split(' ')[1];
      const decoded = Buffer.from(base64Credentials, 'base64').toString('utf-8');
      const [username, password] = decoded.split(':');

      if (!username || !password) {
        return NextResponse.json(
          { error: 'Invalid token format' },
          { status: 401 }
        );
      }

      // Verify credentials
      const isValid = await verifyCredentials(username, password);
      
      if (!isValid) {
        return NextResponse.json(
          { error: 'Invalid credentials' },
          { status: 401 }
        );
      }

      return NextResponse.json({ valid: true });
    } catch (error) {
      return NextResponse.json(
        { error: 'Invalid token' },
        { status: 401 }
      );
    }
  } catch (error) {
    console.error('Auth verification error:', error);
    return NextResponse.json(
      { error: 'Failed to verify auth' },
      { status: 500 }
    );
  }
}
