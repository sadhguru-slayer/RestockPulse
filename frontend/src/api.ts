import type {
  BillingStatus,
  DashboardResponse,
  ShopSettings,
  SubscribeResponse,
  Subscriber,
} from './types';

declare global {
  interface Window {
    shopify?: {
      idToken: () => Promise<string>;
      toast?: {
        show: (message: string, opts?: { isError?: boolean; duration?: number }) => void;
      };
      config?: {
        shop?: string;
        apiKey?: string;
      };
      saveBar?: {
        show: (id: string) => Promise<void>;
        hide: (id: string) => Promise<void>;
      };
    };
  }
}

async function getAuthHeaders(): Promise<Record<string, string>> {
  const headers: Record<string, string> = {
    'Content-Type': 'application/json',
  };
  try {
    const token = await window.shopify?.idToken();
    if (token) {
      headers['Authorization'] = `Bearer ${token}`;
    }
  } catch {
    // Outside Shopify Admin (local dev without App Bridge), continue without Bearer token.
  }
  return headers;
}

async function apiFetch<T>(path: string, init: RequestInit = {}): Promise<T> {
  const authHeaders = await getAuthHeaders();
  const res = await fetch(path, {
    ...init,
    headers: {
      ...authHeaders,
      ...(init.headers as Record<string, string> | undefined),
    },
  });

  if (!res.ok) {
    let message = `Request failed (${res.status})`;
    try {
      const body = (await res.json()) as { error?: string; message?: string };
      message = body.error || body.message || message;
    } catch {
      const text = await res.text().catch(() => '');
      if (text) message = text;
    }
    throw new Error(message);
  }

  if (res.status === 204) {
    return undefined as T;
  }
  return (await res.json()) as T;
}

export function showToast(message: string, isError = false): void {
  window.shopify?.toast?.show(message, { isError, duration: 3500 });
}

export const api = {
  getDashboard(): Promise<DashboardResponse> {
    return apiFetch<DashboardResponse>('/api/dashboard');
  },

  completeOnboarding(): Promise<{ ok?: boolean }> {
    return apiFetch<{ ok?: boolean }>('/api/onboarding/complete', {
      method: 'POST',
      body: JSON.stringify({}),
    });
  },

  async getSubscribers(status?: string, q?: string): Promise<Subscriber[]> {
    const params = new URLSearchParams();
    if (status && status !== 'all') params.set('status', status);
    if (q && q.trim()) params.set('q', q.trim());
    const qs = params.toString();
    const data = await apiFetch<{ subscribers?: Subscriber[] } | Subscriber[]>(
      `/api/subscribers${qs ? `?${qs}` : ''}`
    );
    return Array.isArray(data) ? data : data.subscribers ?? [];
  },

  deleteSubscriber(id: number | string): Promise<void> {
    return apiFetch<void>(`/api/subscribers/${encodeURIComponent(String(id))}`, {
      method: 'DELETE',
    });
  },

  async exportSubscribersCsv(): Promise<void> {
    const headers = await getAuthHeaders();
    delete headers['Content-Type'];
    const res = await fetch('/api/subscribers/export', { headers });
    if (!res.ok) {
      throw new Error(`Export failed (${res.status})`);
    }
    const blob = await res.blob();
    const url = URL.createObjectURL(blob);
    const link = document.createElement('a');
    link.href = url;
    link.download = `restockpulse-subscribers-${new Date().toISOString().slice(0, 10)}.csv`;
    document.body.appendChild(link);
    link.click();
    link.remove();
    URL.revokeObjectURL(url);
  },

  getSettings(): Promise<ShopSettings> {
    return apiFetch<ShopSettings>('/api/settings');
  },

  updateSettings(settings: ShopSettings): Promise<ShopSettings> {
    return apiFetch<ShopSettings>('/api/settings', {
      method: 'PUT',
      body: JSON.stringify(settings),
    });
  },

  getBillingStatus(): Promise<BillingStatus> {
    return apiFetch<BillingStatus>('/api/billing/status');
  },

  subscribePro(): Promise<SubscribeResponse> {
    return apiFetch<SubscribeResponse>('/api/billing/subscribe', {
      method: 'POST',
      body: JSON.stringify({}),
    });
  },
};
