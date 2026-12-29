/** Discord handles both cases: a first sign-in creates the account. */
export function SignInPage() {
  return (
    <main>
      <h2>Campaign</h2>
      <p>Sign in or sign up with your Discord account to continue.</p>
      <p>
        <a class="primary-button" style={{ textDecoration: 'none' }} href="/auth/discord/login">
          Continue with Discord
        </a>
      </p>
    </main>
  );
}
