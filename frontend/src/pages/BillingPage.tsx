import { useCallback, useEffect, useState } from 'react';
import {
  Badge,
  Banner,
  BlockStack,
  Button,
  Card,
  Divider,
  InlineGrid,
  InlineStack,
  List,
  Page,
  ProgressBar,
  SkeletonBodyText,
  Text,
} from '@shopify/polaris';
import { api, showToast } from '../api';
import type { BillingStatus } from '../types';

export function BillingPage() {
  const [billing, setBilling] = useState<BillingStatus | null>(null);
  const [loading, setLoading] = useState(true);
  const [upgrading, setUpgrading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const loadBilling = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const res = await api.getBillingStatus();
      setBilling(res);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to load billing status');
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void loadBilling();
  }, [loadBilling]);

  const handleUpgrade = async () => {
    setUpgrading(true);
    setError(null);
    try {
      const { confirmation_url } = await api.subscribePro();
      if (!confirmation_url) {
        throw new Error('No Shopify confirmation URL returned');
      }
      window.open(confirmation_url, '_top');
    } catch (err) {
      const msg = err instanceof Error ? err.message : 'Could not start Pro subscription';
      setError(msg);
      showToast(msg, true);
    } finally {
      setUpgrading(false);
    }
  };

  const isPro = billing?.plan?.toLowerCase() === 'pro';
  const used = billing?.alerts_used_month ?? 0;
  const limit = billing?.alerts_limit ?? 50;
  const progressPct = isPro || limit <= 0 ? 0 : Math.min(100, Math.round((used / limit) * 100));

  return (
    <Page title="Plans & Usage" subtitle="Simple pricing that scales with your recovered revenue">
      <BlockStack gap="500">
        {error && (
          <Banner tone="critical" title="Billing error" onDismiss={() => setError(null)}>
            <p>{error}</p>
          </Banner>
        )}

        <Card>
          <BlockStack gap="300">
            <InlineStack align="space-between" blockAlign="center">
              <Text as="h2" variant="headingMd">
                Monthly Alert Usage
              </Text>
              <Badge tone={isPro ? 'success' : 'info'}>
                {isPro ? 'Pro Plan' : 'Free Plan'}
              </Badge>
            </InlineStack>

            {loading ? (
              <SkeletonBodyText lines={2} />
            ) : (
              <BlockStack gap="200">
                <InlineStack align="space-between">
                  <Text as="span" variant="bodyMd">
                    {isPro
                      ? `${used} alerts sent this month (Unlimited)`
                      : `${used} / ${limit} alerts sent this month`}
                  </Text>
                  {!isPro && (
                    <Text as="span" variant="bodySm" tone="subdued">
                      {progressPct}% used
                    </Text>
                  )}
                </InlineStack>
                {!isPro && (
                  <ProgressBar
                    progress={progressPct}
                    tone={progressPct >= 90 ? 'critical' : 'primary'}
                    size="small"
                  />
                )}
              </BlockStack>
            )}
          </BlockStack>
        </Card>

        <InlineGrid columns={{ xs: 1, md: 2 }} gap="400">
          <Card>
            <BlockStack gap="400">
              <InlineStack align="space-between" blockAlign="center">
                <Text as="h3" variant="headingLg">
                  Free
                </Text>
                {!isPro && <Badge tone="info">Current Plan</Badge>}
              </InlineStack>
              <Text as="p" variant="headingXl">
                $0<Text as="span" variant="bodyMd" tone="subdued">/month</Text>
              </Text>
              <Divider />
              <List>
                <List.Item>Up to 50 back-in-stock alerts / month</List.Item>
                <List.Item>Theme App Extension widget</List.Item>
                <List.Item>Click &amp; revenue attribution dashboard</List.Item>
                <List.Item>CSV subscriber export</List.Item>
              </List>
            </BlockStack>
          </Card>

          <Card>
            <BlockStack gap="400">
              <InlineStack align="space-between" blockAlign="center">
                <Text as="h3" variant="headingLg">
                  Pro
                </Text>
                {isPro ? (
                  <Badge tone="success">Active</Badge>
                ) : (
                  <Badge tone="attention">7-day free trial</Badge>
                )}
              </InlineStack>
              <Text as="p" variant="headingXl">
                $19<Text as="span" variant="bodyMd" tone="subdued">/month</Text>
              </Text>
              <Divider />
              <List>
                <List.Item>Unlimited back-in-stock alerts</List.Item>
                <List.Item>Custom sender name, reply-to &amp; brand colors</List.Item>
                <List.Item>Priority alert queue delivery</List.Item>
                <List.Item>7-day free trial via Shopify Billing</List.Item>
              </List>
              {!isPro && (
                <Button
                  variant="primary"
                  size="large"
                  loading={upgrading}
                  disabled={loading}
                  onClick={() => void handleUpgrade()}
                >
                  Start 7-Day Free Trial ($19/mo)
                </Button>
              )}
            </BlockStack>
          </Card>
        </InlineGrid>
      </BlockStack>
    </Page>
  );
}
