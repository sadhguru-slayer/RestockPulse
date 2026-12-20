export interface DashboardKPIs {
  waiting_subscribers: number;
  alerts_sent_30d: number;
  click_rate: number;
  recovered_cents: number;
}

export interface OnboardingState {
  theme_embed_enabled: boolean;
  settings_configured: boolean;
  plan_selected: boolean;
  completed?: boolean;
}

export interface RecentEvent {
  id: number | string;
  email: string;
  product_title: string;
  variant_title: string;
  status: 'waiting' | 'queued' | 'notified' | 'converted' | string;
  recovered_cents?: number;
  created_at?: string;
  notified_at?: string | null;
  clicked_at?: string | null;
}

export interface DashboardResponse {
  kpis: DashboardKPIs;
  onboarding: OnboardingState;
  recent_events: RecentEvent[];
  shop?: string;
}

export interface Subscriber {
  id: number | string;
  product_id?: string;
  variant_id?: string;
  product_title: string;
  variant_title: string;
  product_handle?: string;
  variant_image_url?: string;
  email: string;
  status: 'waiting' | 'queued' | 'notified' | 'converted' | string;
  notified_at?: string | null;
  clicked_at?: string | null;
  recovered_cents?: number;
  created_at: string;
}

export interface ShopSettings {
  sender_name: string;
  reply_to_email: string;
  email_subject: string;
  email_body: string;
  brand_color: string;
  button_text: string;
  show_branding: boolean;
}

export interface BillingStatus {
  plan: 'free' | 'pro' | string;
  subscription_status?: string;
  alerts_used_month: number;
  alerts_limit: number;
}

export interface SubscribeResponse {
  confirmation_url: string;
}
