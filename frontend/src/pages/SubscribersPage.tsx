import { useCallback, useEffect, useState } from 'react';
import {
  Badge,
  Banner,
  BlockStack,
  Button,
  Card,
  DataTable,
  EmptyState,
  InlineStack,
  Page,
  SkeletonBodyText,
  Tabs,
  Text,
  TextField,
} from '@shopify/polaris';
import { DeleteIcon, ExportIcon } from '@shopify/polaris-icons';
import { api, showToast } from '../api';
import type { Subscriber } from '../types';
import { formatCurrencyCents, formatDateTime, statusBadgeTone } from '../utils/format';

const STATUS_TABS = [
  { id: 'all', content: 'All' },
  { id: 'waiting', content: 'Waiting' },
  { id: 'notified', content: 'Notified' },
  { id: 'converted', content: 'Converted' },
];

export function SubscribersPage() {
  const [selectedTab, setSelectedTab] = useState(0);
  const [searchQuery, setSearchQuery] = useState('');
  const [subscribers, setSubscribers] = useState<Subscriber[]>([]);
  const [loading, setLoading] = useState(true);
  const [exporting, setExporting] = useState(false);
  const [deletingId, setDeletingId] = useState<string | number | null>(null);
  const [error, setError] = useState<string | null>(null);

  const activeStatus = STATUS_TABS[selectedTab]?.id ?? 'all';

  const loadSubscribers = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const list = await api.getSubscribers(activeStatus, searchQuery);
      setSubscribers(list);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to load subscribers');
    } finally {
      setLoading(false);
    }
  }, [activeStatus, searchQuery]);

  useEffect(() => {
    const timer = window.setTimeout(() => {
      void loadSubscribers();
    }, 200);
    return () => window.clearTimeout(timer);
  }, [loadSubscribers]);

  const handleExport = async () => {
    setExporting(true);
    try {
      await api.exportSubscribersCsv();
      showToast('Subscribers CSV exported');
    } catch (err) {
      showToast(err instanceof Error ? err.message : 'Failed to export CSV', true);
    } finally {
      setExporting(false);
    }
  };

  const handleDelete = async (id: number | string) => {
    setDeletingId(id);
    try {
      await api.deleteSubscriber(id);
      setSubscribers((prev) => prev.filter((item) => item.id !== id));
      showToast('Subscriber deleted');
    } catch (err) {
      showToast(err instanceof Error ? err.message : 'Failed to delete subscriber', true);
    } finally {
      setDeletingId(null);
    }
  };

  const rows = subscribers.map((sub) => [
    sub.email,
    <BlockStack gap="050" key={`prod-${sub.id}`}>
      <Text as="span" variant="bodyMd" fontWeight="medium">
        {sub.product_title}
      </Text>
      {sub.variant_title && (
        <Text as="span" variant="bodySm" tone="subdued">
          {sub.variant_title}
        </Text>
      )}
    </BlockStack>,
    <Badge key={`badge-${sub.id}`} tone={statusBadgeTone(sub.status)}>
      {sub.status}
    </Badge>,
    sub.recovered_cents ? formatCurrencyCents(sub.recovered_cents) : '—',
    formatDateTime(sub.created_at),
    <Button
      key={`del-${sub.id}`}
      icon={DeleteIcon}
      tone="critical"
      variant="plain"
      accessibilityLabel={`Delete ${sub.email}`}
      loading={deletingId === sub.id}
      onClick={() => void handleDelete(sub.id)}
    />,
  ]);

  return (
    <Page
      title="Subscribers"
      subtitle="Manage shoppers waiting for restocks and track conversions"
      primaryAction={{
        content: 'Export CSV',
        icon: ExportIcon,
        loading: exporting,
        onAction: () => void handleExport(),
      }}
    >
      <BlockStack gap="400">
        {error && (
          <Banner tone="critical" title="Error loading subscribers" onDismiss={() => setError(null)}>
            <p>{error}</p>
          </Banner>
        )}

        <Card padding="0">
          <Tabs tabs={STATUS_TABS} selected={selectedTab} onSelect={setSelectedTab}>
            <div style={{ padding: '16px' }}>
              <BlockStack gap="400">
                <InlineStack align="space-between" blockAlign="center" gap="300">
                  <div style={{ flex: 1 }}>
                    <TextField
                      label="Search subscribers"
                      labelHidden
                      placeholder="Search by email or product title..."
                      value={searchQuery}
                      onChange={setSearchQuery}
                      autoComplete="off"
                      clearButton
                      onClearButtonClick={() => setSearchQuery('')}
                    />
                  </div>
                  <Text as="span" variant="bodySm" tone="subdued">
                    {subscribers.length} {subscribers.length === 1 ? 'result' : 'results'}
                  </Text>
                </InlineStack>

                {loading ? (
                  <SkeletonBodyText lines={5} />
                ) : subscribers.length === 0 ? (
                  <EmptyState
                    heading="No subscribers found"
                    image="https://cdn.shopify.com/s/files/1/0262/4071/2726/files/emptystate-files.png"
                  >
                    <p>
                      Try clearing your filters or wait for customers to request restock alerts on
                      sold-out products.
                    </p>
                  </EmptyState>
                ) : (
                  <DataTable
                    columnContentTypes={['text', 'text', 'text', 'numeric', 'text', 'text']}
                    headings={['Email', 'Product / Variant', 'Status', 'Recovered', 'Joined', '']}
                    rows={rows}
                  />
                )}
              </BlockStack>
            </div>
          </Tabs>
        </Card>
      </BlockStack>
    </Page>
  );
}
