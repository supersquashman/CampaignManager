import { LocationProvider, Router, Route, useLocation } from 'preact-iso';
import { MissionsPage } from './features/missions/missions-page';
import { CharactersPage } from './features/characters/characters-page';
import { PollsPage } from './features/polls/polls-page';
import { AuthProvider, useAuth } from './core/auth';
import { SignInPage } from './features/users/sign-in-page';

const NAV = [
  { href: '#', label: 'Home'},
  { href: '/missions', label: 'Missions' },
  { href: '/characters', label: 'Characters' },
  { href: '/polls', label: 'Polls' },
  { href: '#', label: 'Rules'},
  { href: '#', label: 'World Info'}
];

function Shell() {
  const { path } = useLocation();
  const { currentUser, signOut } = useAuth();
  return (
    <>
      <header class="top">
        <h1>Campaign</h1>
        <nav>
          {NAV.map((n) => (
            <a key={n.href} href={n.href} class={path.startsWith(n.href) ? 'is-active' : ''}>
              {n.label}
            </a>
          ))}
        </nav>
        <button class="tab" onClick={signOut}>
          Sign out {currentUser?.display_name}
        </button>
      </header>
      <main>
        <Router>
          <Route path="/" component={MissionsPage} />
          <Route path="/missions" component={MissionsPage} />
          <Route path="/characters" component={CharactersPage} />
          <Route path="/polls" component={PollsPage} />
          <Route default component={() => <p class="note">Page not found.</p>} />
        </Router>
      </main>
    </>
  );
}

function SignedInOnly() {
  const { currentUser, loading } = useAuth();
  if (loading) return <main><p class="note">Loading…</p></main>;
  if (!currentUser) return <SignInPage />;
  return (
    <LocationProvider>
      <Shell />
    </LocationProvider>
  );
}

export function App() {
  return (
    <AuthProvider>
      <SignedInOnly />
    </AuthProvider>
  );
}

// export function App() {
//   return (
//     <LocationProvider>
//       <Shell />
//     </LocationProvider>
//   );
// }
