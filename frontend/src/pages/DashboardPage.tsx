import { useCallback, useEffect, useState } from 'react';
import {
  Badge,
  Banner,
  BlockStack,
  Box,
  Button,
  Card,
  DataTable,
  InlineGrid,
  InlineStack,
  Layout,
  Page,
  SkeletonBodyText,
  Text,
} from '@shopify/polaris';
import { CheckCircleIcon } from '@shopify/polaris-icons';
import { api, showToast } from '../api';
import type { RoutePath } from '../App';
import type { DashboardResponse } from '../types';
import {
  formatCurrencyCents,
  formatDateTime,
  formatPercent,
  statusBadgeTone,
} from '../utils/format';

interface DashboardPageProps {
  onNavigate: (path: RoutePath) => void;
}

export function DashboardPage({ onNavigate }: DashboardPageProps) {
  const [data, setData] = useState<DashboardResponse | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [completingOnboarding, setCompletingOnboarding] = useState(false);

  const loadDashboard = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const res = await api.getDashboard();
      setData(res);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to load dashboard');
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void loadDashboard();
  }, [loadDashboard]);

  const handleCompleteOnboarding = async () => {
    setCompletingOnboarding(true);
    try {
      await api.completeOnboarding();
      showToast('Onboarding marked complete');
      await loadDashboard();
    } catch (err) {
      showToast(err instanceof Error ? err.message : 'Failed to update onboarding', true);
    } finally {
      setCompletingOnboarding(false);
    }
  };

  const shopDomain = data?.shop || window.shopify?.config?.shop || '';
  const themeEditorUrl = shopDomain
    ? `https://${shopDomain}/admin/themes/current/editor?context=apps`
    : undefined;

  const kpis = data?.kpis;
  const onboarding = data?.onboarding;
  const recentEvents = data?.recent_events ?? [];

  const eventRows = recentEvents.map((ev) => [
    ev.email,
    `${ev.product_title}${ev.variant_title ? ` — ${ev.variant_title}` : ''}`,
    <Badge key={`status-${ev.id}`} tone={statusBadgeTone(ev.status)}>
      {ev.status}
    </Badge>,
    ev.recovered_cents ? formatCurrencyCents(ev.recovered_cents) : '—',
    formatDateTime(ev.notified_at || ev.created_at),
  ]);

  return (
    <Page
      title="RestockPulse Dashboard"
      subtitle="Back-in-stock alerts and recovered revenue overview"
      primaryAction={{
        content: 'View Subscribers',
        onAction: () => onNavigate('/subscribers'),
      }}
      secondaryActions={[
        {
          content: 'Email Settings',
          onAction: () => onNavigate('/settings'),
        },
        {
          content: 'Plans & Usage',
          onAction: () => onNavigate('/billing'),
        },
      ]}
    >
      <BlockStack gap="500">
        {error && (
          <Banner tone="critical" title="Could not load dashboard" onDismiss={() => setError(null)}>
            <p>{error}</p>
          </Banner>
        )}

        <InlineGrid columns={{ xs: 1, sm: 2, md: 4 }} gap="400">
          <Card>
            <BlockStack gap="200">
              <Text as="h2" variant="headingSm" tone="subdued">
                Waiting Subscribers
              </Text>
              {loading ? (
                <SkeletonBodyText lines={1} />
              ) : (
                <Text as="p" variant="headingXl">
                  {kpis?.waiting_subscribers ?? 0}
                </Text>
              )}
            </BlockStack>
          </Card>

          <Card>
            <BlockStack gap="200">
              <Text as="h2" variant="headingSm" tone="subdued">
                Alerts Sent (30d)
              </Text>
              {loading ? (
                <SkeletonBodyText lines={1} />
              ) : (
                <Text as="p" variant="headingXl">
                  {kpis?.alerts_sent_30d ?? 0}
                </Text>
              )}
            </BlockStack>
          </Card>

          <Card>
            <BlockStack gap="200">
              <Text as="h2" variant="headingSm" tone="subdued">
                Click Rate
              </Text>
              {loading ? (
                <SkeletonBodyText lines={1} />
              ) : (
                <Text as="p" variant="headingXl">
                  {formatPercent(kpis?.click_rate ?? 0)}
                </Text>
              )}
            </BlockStack>
          </Card>

          <Card>
            <BlockStack gap="200">
              <Text as="h2" variant="headingSm" tone="subdued">
                Recovered Revenue
              </Text>
              {loading ? (
                <SkeletonBodyText lines={1} />
              ) : (
                <Text as="p" variant="headingXl">
                  {formatCurrencyCents(kpis?.recovered_cents ?? 0)}
                </Text>
              )}
            </BlockStack>
          </Card>
        </InlineGrid>

        {!loading && data && !onboarding?.completed && (
          <Layout>
            <Layout.Section>
              <Card>
                <BlockStack gap="400">
                  <InlineStack align="space-between" blockAlign="center">
                    <BlockStack gap="100">
                      <Text as="h2" variant="headingMd">
                        Setup Checklist
                      </Text>
                      <Text as="p" variant="bodyMd" tone="subdued">
                        Complete these steps to start capturing and converting back-in-stock demand.
                      </Text>
                    </BlockStack>
                    <Button
                      onClick={handleCompleteOnboarding}
                      loading={completingOnboarding}
                      variant="secondary"
                    >
                      Mark Setup Complete
                    </Button>
                  </InlineStack>

                  <BlockStack gap="300">
                    <Box
                      padding="300"
                      background="bg-surface-secondary"
                      borderRadius="200"
                    >
                      <InlineStack align="space-between" blockAlign="center">
                        <InlineStack gap="200" blockAlign="center">
                          {onboarding?.theme_embed_enabled && (
                            <CheckCircleIcon width={20} height={20} />
                          )}
                          <BlockStack gap="050">
                            <Text as="span" variant="bodyMd" fontWeight="semibold">
                              1. Enable RestockPulse in Theme Editor
                            </Text>
                            <Text as="span" variant="bodySm" tone="subdued">
                              Add the Notify Me block or App Embed to your product pages.
                            </Text>
                          </BlockStack>
                        </InlineStack>
                        <Button
                          url={themeEditorUrl}
                          external
                          disabled={!themeEditorUrl}
                          size="slim"
                        >
                          Open Theme Editor
                        </Button>
                      </InlineStack>
                    </Box>

                    <Box
                      padding="300"
                      background="bg-surface-secondary"
                      borderRadius="200"
                    >
                      <InlineStack align="space-between" blockAlign="center">
                        <InlineStack gap="200" blockAlign="center">
                          {onboarding?.settings_configured && (
                            <CheckCircleIcon width={20} height={20} />
                          )}
                          <BlockStack gap="050">
                            <Text as="span" variant="bodyMd" fontWeight="semibold">
                              2. Customize Restock Email Template
                            </Text>
                            <Text as="span" variant="bodySm" tone="subdued">
                              Set your sender name, subject line, and brand color.
                            </Text>
                          </BlockStack>
                        </InlineStack>
                        <Button onClick={() => onNavigate('/settings')} size="slim">
                          Customize Email
                        </Button>
                      </InlineStack>
                    </Box>

                    <Box
                      padding="300"
                      background="bg-surface-secondary"
                      borderRadius="200"
                    >
                      <InlineStack align="space-between" blockAlign="center">
                        <InlineStack gap="200" blockAlign="center">
                          {onboarding?.plan_selected && (
                            <CheckCircleIcon width={20} height={20} />
                          )}
                          <BlockStack gap="050">
                            <Text as="span" variant="bodyMd" fontWeight="semibold">
                              3. Choose Your Plan
                            </Text>
                            <Text as="span" variant="bodySm" tone="subdued">
                              Start free (50 alerts/month) or unlock unlimited alerts with Pro.
                            </Text>
                          </BlockStack>
                        </InlineStack>
                        <Button onClick={() => onNavigate('/billing')} size="slim">
                          View Plans
                        </Button>
                      </InlineStack>
                    </Box>
                  </BlockStack>
                </BlockStack>
              </Card>
            </Layout.Section>
          </Layout>
        )}

        <Card>
          <BlockStack gap="300">
            <InlineStack align="space-between" blockAlign="center">
              <Text as="h2" variant="headingMd">
                Recent Restock Events
              </Text>
              <Button variant="plain" onClick={() => onNavigate('/subscribers')}>
                See all subscribers
              </Button>
            </InlineStack>

            {loading ? (
              <SkeletonBodyText lines={4} />
            ) : eventRows.length === 0 ? (
              <Text as="p" variant="bodyMd" tone="subdued">
                No restock alerts or signups yet. Once shoppers subscribe on a sold-out product,
                events will appear here.
              </Text>
            ) : (
              <DataTable
                columnContentTypes={['text', 'text', 'text', 'numeric', 'text']}
                headings={['Subscriber', 'Product / Variant', 'Status', 'Recovered', 'Timestamp']}
                rows={eventRows}
              />
            )}
          </BlockStack>
        </Card>
      </BlockStack>
    </Page>
  );
}
