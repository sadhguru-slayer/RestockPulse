import { useCallback, useEffect, useMemo, useState } from 'react';
import {
  Banner,
  BlockStack,
  Box,
  Button,
  Card,
  Checkbox,
  Divider,
  FormLayout,
  InlineStack,
  Layout,
  Page,
  SkeletonBodyText,
  Tag,
  Text,
  TextField,
} from '@shopify/polaris';
import { SaveBar } from '@shopify/app-bridge-react';
import { api, showToast } from '../api';
import type { ShopSettings } from '../types';

const DEFAULT_SETTINGS: ShopSettings = {
  sender_name: 'RestockPulse',
  reply_to_email: '',
  email_subject: '{{product_title}} is back in stock!',
  email_body:
    'Good news! {{product_title}} ({{variant_title}}) at {{shop_name}} is back in stock. Grab yours before it sells out again.',
  brand_color: '#111827',
  button_text: 'Shop Now',
  show_branding: true,
};

const MERGE_TAGS = ['{{product_title}}', '{{variant_title}}', '{{shop_name}}'] as const;

function applyPreviewTags(text: string): string {
  return text
    .replace(/\{\{product_title\}\}/g, 'Classic Canvas Sneakers')
    .replace(/\{\{variant_title\}\}/g, 'Navy / Size 10')
    .replace(/\{\{shop_name\}\}/g, 'Acme Demo Store');
}

export function SettingsPage() {
  const [form, setForm] = useState<ShopSettings>(DEFAULT_SETTINGS);
  const [saved, setSaved] = useState<ShopSettings>(DEFAULT_SETTINGS);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const isDirty = useMemo(() => JSON.stringify(form) !== JSON.stringify(saved), [form, saved]);

  const loadSettings = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const res = await api.getSettings();
      const merged = { ...DEFAULT_SETTINGS, ...res };
      setForm(merged);
      setSaved(merged);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to load settings');
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void loadSettings();
  }, [loadSettings]);

  const handleSave = async () => {
    setSaving(true);
    setError(null);
    try {
      const updated = await api.updateSettings(form);
      const merged = { ...DEFAULT_SETTINGS, ...updated };
      setForm(merged);
      setSaved(merged);
      showToast('Email settings saved');
    } catch (err) {
      const msg = err instanceof Error ? err.message : 'Failed to save settings';
      setError(msg);
      showToast(msg, true);
    } finally {
      setSaving(false);
    }
  };

  const handleDiscard = () => {
    setForm(saved);
  };

  const appendMergeTag = (tag: string) => {
    setForm((prev) => ({
      ...prev,
      email_body: prev.email_body ? `${prev.email_body} ${tag}` : tag,
    }));
  };

  const previewSubject = applyPreviewTags(form.email_subject || DEFAULT_SETTINGS.email_subject);
  const previewBody = applyPreviewTags(form.email_body || DEFAULT_SETTINGS.email_body);
  const safeColor = /^#[0-9a-fA-F]{3,8}$/.test(form.brand_color) ? form.brand_color : '#111827';

  return (
    <Page
      title="Email Settings"
      subtitle="Customize the back-in-stock notification email sent to shoppers"
      primaryAction={{
        content: 'Save Settings',
        loading: saving,
        disabled: loading || !isDirty,
        onAction: () => void handleSave(),
      }}
    >
      <SaveBar id="settings-save-bar" open={isDirty}>
        <button variant="primary" onClick={() => void handleSave()} disabled={saving}>
          Save
        </button>
        <button onClick={handleDiscard} disabled={saving}>
          Discard
        </button>
      </SaveBar>

      <BlockStack gap="400">
        {error && (
          <Banner tone="critical" title="Settings error" onDismiss={() => setError(null)}>
            <p>{error}</p>
          </Banner>
        )}

        {loading ? (
          <Card>
            <SkeletonBodyText lines={8} />
          </Card>
        ) : (
          <Layout>
            <Layout.Section>
              <Card>
                <FormLayout>
                  <FormLayout.Group>
                    <TextField
                      label="Sender Name"
                      value={form.sender_name}
                      onChange={(value) => setForm((prev) => ({ ...prev, sender_name: value }))}
                      autoComplete="off"
                      helpText="Displayed in the customer's inbox as the sender."
                    />
                    <TextField
                      label="Reply-To Email"
                      type="email"
                      value={form.reply_to_email}
                      onChange={(value) => setForm((prev) => ({ ...prev, reply_to_email: value }))}
                      placeholder="support@yourstore.com"
                      autoComplete="email"
                      helpText="Replies from shoppers go to this address."
                    />
                  </FormLayout.Group>

                  <TextField
                    label="Email Subject"
                    value={form.email_subject}
                    onChange={(value) => setForm((prev) => ({ ...prev, email_subject: value }))}
                    autoComplete="off"
                  />

                  <BlockStack gap="200">
                    <TextField
                      label="Email Body"
                      value={form.email_body}
                      onChange={(value) => setForm((prev) => ({ ...prev, email_body: value }))}
                      multiline={5}
                      autoComplete="off"
                    />
                    <InlineStack gap="200" blockAlign="center">
                      <Text as="span" variant="bodySm" tone="subdued">
                        Insert merge tag:
                      </Text>
                      {MERGE_TAGS.map((tag) => (
                        <Tag key={tag} onClick={() => appendMergeTag(tag)}>
                          {tag}
                        </Tag>
                      ))}
                    </InlineStack>
                  </BlockStack>

                  <FormLayout.Group>
                    <TextField
                      label="Brand Color (Hex)"
                      value={form.brand_color}
                      onChange={(value) => setForm((prev) => ({ ...prev, brand_color: value }))}
                      placeholder="#111827"
                      autoComplete="off"
                      prefix={
                        <span
                          style={{
                            display: 'inline-block',
                            width: 14,
                            height: 14,
                            borderRadius: 3,
                            backgroundColor: safeColor,
                            border: '1px solid rgba(0,0,0,0.2)',
                          }}
                        />
                      }
                    />
                    <TextField
                      label="CTA Button Text"
                      value={form.button_text}
                      onChange={(value) => setForm((prev) => ({ ...prev, button_text: value }))}
                      placeholder="Shop Now"
                      autoComplete="off"
                    />
                  </FormLayout.Group>

                  <Checkbox
                    label="Show 'Powered by RestockPulse' footer"
                    checked={form.show_branding}
                    onChange={(checked) => setForm((prev) => ({ ...prev, show_branding: checked }))}
                  />

                  <InlineStack align="end">
                    <Button
                      variant="primary"
                      loading={saving}
                      disabled={!isDirty}
                      onClick={() => void handleSave()}
                    >
                      Save Settings
                    </Button>
                  </InlineStack>
                </FormLayout>
              </Card>
            </Layout.Section>

            <Layout.Section variant="oneThird">
              <Card>
                <BlockStack gap="300">
                  <Text as="h2" variant="headingMd">
                    Live Email Preview
                  </Text>
                  <Divider />
                  <Box
                    padding="400"
                    background="bg-surface-secondary"
                    borderRadius="200"
                  >
                    <BlockStack gap="300">
                      <BlockStack gap="050">
                        <Text as="span" variant="bodySm" tone="subdued">
                          From: {form.sender_name || 'RestockPulse'}
                          {form.reply_to_email ? ` (${form.reply_to_email})` : ''}
                        </Text>
                        <Text as="p" variant="headingSm">
                          {previewSubject}
                        </Text>
                      </BlockStack>
                      <Divider />
                      <Text as="p" variant="bodyMd">
                        {previewBody}
                      </Text>
                      <div>
                        <span
                          style={{
                            display: 'inline-block',
                            backgroundColor: safeColor,
                            color: '#ffffff',
                            padding: '10px 18px',
                            borderRadius: '6px',
                            fontWeight: 600,
                            fontSize: '14px',
                          }}
                        >
                          {form.button_text || 'Shop Now'}
                        </span>
                      </div>
                      {form.show_branding && (
                        <Text as="p" variant="bodySm" tone="subdued">
                          Powered by RestockPulse
                        </Text>
                      )}
                    </BlockStack>
                  </Box>
                </BlockStack>
              </Card>
            </Layout.Section>
          </Layout>
        )}
      </BlockStack>
    </Page>
  );
}
