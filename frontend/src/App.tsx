import { useCallback, useEffect, useState } from 'react';
import { AppProvider, Box, InlineStack, Link, Text } from '@shopify/polaris';
import enTranslations from '@shopify/polaris/locales/en.json';
import { NavMenu } from '@shopify/app-bridge-react';
import { DashboardPage } from './pages/DashboardPage';
import { SubscribersPage } from './pages/SubscribersPage';
import { SettingsPage } from './pages/SettingsPage';
import { BillingPage } from './pages/BillingPage';

export type RoutePath = '/' | '/subscribers' | '/settings' | '/billing';

function parseHashRoute(): RoutePath {
  const hash = window.location.hash.replace(/^#/, '');
  if (hash === '/subscribers' || hash === '/settings' || hash === '/billing') {
    return hash;
  }
  return '/';
}

export function App() {
  const [route, setRoute] = useState<RoutePath>(parseHashRoute);

  useEffect(() => {
    const onHashChange = () => setRoute(parseHashRoute());
    window.addEventListener('hashchange', onHashChange);
    return () => window.removeEventListener('hashchange', onHashChange);
  }, []);

  const navigate = useCallback((target: RoutePath) => {
    window.location.hash = target === '/' ? '' : `#${target}`;
    setRoute(target);
  }, []);

  const handleNavClick = useCallback(
    (e: React.MouseEvent<HTMLAnchorElement>, target: RoutePath) => {
      e.preventDefault();
      navigate(target);
    },
    [navigate]
  );

  return (
    <AppProvider i18n={enTranslations}>
      <NavMenu>
        <a href="#/" rel="home" onClick={(e) => handleNavClick(e, '/')}>
          Dashboard
        </a>
        <a href="#/subscribers" onClick={(e) => handleNavClick(e, '/subscribers')}>
          Subscribers
        </a>
        <a href="#/settings" onClick={(e) => handleNavClick(e, '/settings')}>
          Email Settings
        </a>
        <a href="#/billing" onClick={(e) => handleNavClick(e, '/billing')}>
          Plans
        </a>
      </NavMenu>

      {route === '/' && <DashboardPage onNavigate={navigate} />}
      {route === '/subscribers' && <SubscribersPage />}
      {route === '/settings' && <SettingsPage />}
      {route === '/billing' && <BillingPage />}

      <Box paddingBlockStart="600" paddingBlockEnd="600">
        <InlineStack align="center" gap="400">
          <Link url="/privacy" external>
            Privacy Policy
          </Link>
          <Text as="span" variant="bodySm" tone="subdued">
            ·
          </Text>
          <Link url="/terms" external>
            Terms of Service
          </Link>
        </InlineStack>
      </Box>
    </AppProvider>
  );
}
