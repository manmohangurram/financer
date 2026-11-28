import { getAccessToken } from './transport';

// window.__API_BASE__ is injected at runtime by the Go server from the
// FINANCER_DOMAIN_URL env (empty → same-origin). VITE_API_URL/PROD fallbacks
// cover dev and non-container production builds.
export const API_BASE: string =
  (window as any).__API_BASE__ || import.meta.env.VITE_API_URL || (import.meta.env.PROD ? '' : 'http://localhost:8080');

export interface AccountServiceClient {
  createAccount: (req: unknown) => Promise<any>;
  updateAccount: (req: unknown) => Promise<any>;
  deleteAccount: (req: unknown) => Promise<any>;
  archiveAccount: (req: unknown) => Promise<any>;
  restoreAccount: (req: unknown) => Promise<any>;
  getAccount: (req: unknown) => Promise<any>;
  listAccounts: (req: unknown) => Promise<any>;
}

export interface CategoryServiceClient {
  createCategories: (req: unknown) => Promise<any>;
  updateCategories: (req: unknown) => Promise<any>;
  deleteCategories: (req: unknown) => Promise<any>;
  listCategories: (req: unknown) => Promise<any>;
  setCategoryBudget: (req: unknown) => Promise<any>;
}

export interface TransactionServiceClient {
  createTransactions: (req: unknown) => Promise<any>;
  updateTransactions: (req: unknown) => Promise<any>;
  deleteTransactions: (req: unknown) => Promise<any>;
  listTransactions: (req: unknown) => Promise<any>;
  findDuplicates: (req: unknown) => Promise<any>;
}

export interface RuleServiceClient {
  createRule: (req: unknown) => Promise<any>;
  updateRule: (req: unknown) => Promise<any>;
  deleteRule: (req: unknown) => Promise<any>;
  listRules: (req: unknown) => Promise<any>;
  previewRule: (req: unknown) => Promise<any>;
  runRule: (req: unknown) => Promise<any>;
}

export interface TransferServiceClient {
  linkTransfers: (req: unknown) => Promise<any>;
  unlinkTransfers: (req: unknown) => Promise<any>;
  createCounterpart: (req: unknown) => Promise<any>;
}

export interface AnalyticsServiceClient {
  dashboard: (req: unknown) => Promise<DashboardData>;
  spending: (req: unknown) => Promise<any>;
}

export interface DashboardBucket {
  key: string;
  label: string;
  amount: number;
}

export interface DashboardTopCategory {
  name: string;
  amount: number;
  share: number;
}

export interface DashboardBudget {
  planned: number;
  spent: number;
  left: number;
  used: number;
  hasBudgets: boolean;
  overCount: number;
}

export interface DashboardMonth {
  label: string;
  from: string;
  to: string;
  daysLeft: number;
  income: number;
  expenses: number;
  net: number;
  averagePerDay: number;
  previousLabel: string;
  previousExpenses: number;
  expenseChangePct: number;
  topCategory?: DashboardTopCategory;
  peakBucket?: DashboardBucket;
  budget: DashboardBudget;
  buckets: DashboardBucket[];
}

export interface DashboardAccount {
  id: string;
  bankName: string;
  nickname: string;
  balance: number;
  type: string;
  endingNumbers?: string;
  createdAt: string;
}

export interface DashboardTransaction {
  id: string;
  name: string;
  amount: number;
  type: string;
  occurredAt: string;
  accountId: string;
  createdAt: string;
  linkedTransferId: string;
  categoryIds?: string[];
  refNo: string;
}

export interface DashboardData {
  totalBalance: number;
  totalIncome: number;
  totalExpenses: number;
  cash: number;
  savings: number;
  debt: number;
  accounts: DashboardAccount[];
  month: DashboardMonth;
  recent: DashboardTransaction[];
  recentTotal: number;
}

export interface ProfileServiceClient {
  getProfile: (req: unknown) => Promise<any>;
  updateProfile: (req: unknown) => Promise<any>;
  changePassword: (req: unknown) => Promise<any>;
  logoutAll: (req: unknown) => Promise<any>;
}

export interface UserKeyServiceClient {
  listKeys: (req: unknown) => Promise<any>;
  createKey: (req: unknown) => Promise<any>;
  deleteKey: (req: unknown) => Promise<any>;
}

export interface StatementMappingServiceClient {
  listStatementMappings: (req?: unknown) => Promise<{ mappings: StatementMappingDto[] }>;
  saveStatementMapping: (req: { name: string; spec: unknown }) => Promise<StatementMappingDto>;
  deleteStatementMapping: (req: { id: string }) => Promise<void>;
}

export interface StatementMappingDto {
  id: string;
  name: string;
  /** Opaque to the API: the import UI owns its shape. */
  spec: unknown;
  createdAt: string;
  updatedAt: string;
}

let _accounts: AccountServiceClient | null = null;
let _categories: CategoryServiceClient | null = null;
let _transactions: TransactionServiceClient | null = null;
let _rules: RuleServiceClient | null = null;
let _transfers: TransferServiceClient | null = null;
let _analytics: AnalyticsServiceClient | null = null;
let _profile: ProfileServiceClient | null = null;
let _statementMappings: StatementMappingServiceClient | null = null;
let _userKeys: UserKeyServiceClient | null = null;

function api(method: 'GET' | 'POST' | 'PUT' | 'DELETE', path: string) {
  return (req: unknown) => {
    const rest: Record<string, any> = { ...(req || {}) };
    let url =
      API_BASE +
      path.replace(/\{([^}]+)\}/g, (_, k: string) => {
        const v = rest[k];
        delete rest[k];
        return encodeURIComponent(v ?? '');
      });
    let body: string | undefined;

    if (method === 'GET') {
      const qs = new URLSearchParams();
      for (const [k, v] of Object.entries(rest)) {
        if (v === undefined || v === null || v === '') continue;
        qs.set(k, Array.isArray(v) ? v.join(',') : String(v));
      }
      const s = qs.toString();
      if (s) url += '?' + s;
    } else {
      body = JSON.stringify(rest);
    }

    return fetch(url, {
      method,
      headers: { 'Content-Type': 'application/json', ...getAuthHeaders() },
      ...(body !== undefined ? { body } : {})
    }).then(async (r) => {
      if (r.status === 204) return undefined;
      const data = await r.json().catch(() => ({}));
      if (!r.ok) {
        const err = new Error(data?.message || `Request failed with ${r.status}`);
        (err as any).status = r.status;
        throw err;
      }
      // Mutations that can move a balance tell the shell to refresh the sidebar.
      if (method !== 'GET' && /^\/api\/(transactions|accounts|transfer-links|rules)/.test(path)) {
        window.dispatchEvent(new CustomEvent('financer:accounts-changed'));
      }
      return data;
    });
  };
}

export function accounts(): AccountServiceClient {
  if (!_accounts) {
    _accounts = {
      createAccount: api('POST', '/api/accounts'),
      updateAccount: api('PUT', '/api/accounts/{id}'),
      deleteAccount: api('DELETE', '/api/accounts/{id}'),
      archiveAccount: api('POST', '/api/accounts/{id}/archive'),
      restoreAccount: api('POST', '/api/accounts/{id}/restore'),
      getAccount: api('GET', '/api/accounts/{id}'),
      listAccounts: api('GET', '/api/accounts')
    };
  }
  return _accounts;
}

export function categories(): CategoryServiceClient {
  if (!_categories) {
    _categories = {
      createCategories: api('POST', '/api/categories'),
      updateCategories: api('PUT', '/api/categories'),
      deleteCategories: api('DELETE', '/api/categories'),
      listCategories: api('GET', '/api/categories'),
      setCategoryBudget: api('PUT', '/api/categories/{id}/budget')
    };
  }
  return _categories;
}

export function transactions(): TransactionServiceClient {
  if (!_transactions) {
    _transactions = {
      createTransactions: api('POST', '/api/transactions'),
      updateTransactions: api('PUT', '/api/transactions'),
      deleteTransactions: api('DELETE', '/api/transactions'),
      listTransactions: api('GET', '/api/transactions'),
      findDuplicates: api('POST', '/api/transactions/duplicates')
    };
  }
  return _transactions;
}

export function rules(): RuleServiceClient {
  if (!_rules) {
    _rules = {
      createRule: api('POST', '/api/rules'),
      updateRule: api('PUT', '/api/rules/{id}'),
      deleteRule: api('DELETE', '/api/rules/{id}'),
      listRules: api('GET', '/api/rules'),
      previewRule: api('POST', '/api/rules/preview'),
      runRule: api('POST', '/api/rules/{id}/run')
    };
  }
  return _rules;
}

export function transfers(): TransferServiceClient {
  if (!_transfers) {
    _transfers = {
      linkTransfers: api('POST', '/api/transfer-links'),
      unlinkTransfers: api('DELETE', '/api/transfer-links'),
      createCounterpart: api('POST', '/api/transfer-links/counterpart')
    };
  }
  return _transfers;
}

export function analytics(): AnalyticsServiceClient {
  if (!_analytics) {
    _analytics = {
      dashboard: api('GET', '/api/dashboard'),
      spending: api('GET', '/api/spending')
    };
  }
  return _analytics;
}

export function profile(): ProfileServiceClient {
  if (!_profile) {
    _profile = {
      getProfile: api('GET', '/api/me/profile'),
      updateProfile: api('PUT', '/api/me/profile'),
      changePassword: api('POST', '/api/me/password'),
      logoutAll: api('POST', '/api/me/logout-all')
    };
  }
  return _profile;
}

export function apiKeys(): UserKeyServiceClient {
  if (!_userKeys) {
    _userKeys = {
      listKeys: api('GET', '/api/me/keys'),
      createKey: api('POST', '/api/me/keys'),
      deleteKey: api('DELETE', '/api/me/keys/{id}')
    };
  }
  return _userKeys;
}

export function statementMappings(): StatementMappingServiceClient {
  if (!_statementMappings) {
    _statementMappings = {
      listStatementMappings: api('GET', '/api/statement-mappings'),
      saveStatementMapping: api('POST', '/api/statement-mappings'),
      deleteStatementMapping: api('DELETE', '/api/statement-mappings/{id}')
    } as StatementMappingServiceClient;
  }
  return _statementMappings;
}

function getAuthHeaders(): Record<string, string> {
  if (typeof window === 'undefined') return {};
  const token = getAccessToken();
  return token ? { Authorization: `Bearer ${token}` } : {};
}
