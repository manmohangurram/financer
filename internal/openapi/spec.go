// Package openapi serves the hand-written OpenAPI description and a Swagger UI
// page at /docs. It covers the routes this backend implements; the removed
// statement-import routes are intentionally absent.
package openapi

import "strings"

// Spec is the OpenAPI 3.0 document for the Financer API.
func Spec() map[string]any {
	return map[string]any{
		"openapi": "3.0.3",
		"info": map[string]any{
			"title":       "Financer API",
			"description": "Personal finance tracker — REST JSON API. All endpoints except /api/auth/* require `Authorization: Bearer <accessToken>`.",
			"version":     "0.4.0",
		},
		"security": []any{map[string]any{"bearer_auth": []any{}}},
		"tags": []any{
			tag("auth", "Authentication"),
			tag("accounts", "Bank accounts"),
			tag("transactions", "Transactions & transfers"),
			tag("categories", "Categories"),
			tag("rules", "Auto-categorization rules"),
			tag("analytics", "Dashboard & spending"),
			tag("settings", "Profile, password, avatar, API keys, saved statement mappings"),
		},
		"paths":      paths(),
		"components": components(),
	}
}

func tag(name, desc string) map[string]any {
	return map[string]any{"name": name, "description": desc}
}

// listAccountsOp is the accounts list: paginated, and scoped by ?status=.
func listAccountsOp() map[string]any {
	o := paginated("accounts", "List accounts", "ListAccounts")
	o["description"] = "Scoped by ?status. Default active: the accounts in the current picture. status=archived returns retired accounts, most recently archived first. The server decides what a status means; an unknown value is a 400."
	params := o["parameters"].([]any)
	o["parameters"] = append(params, map[string]any{
		"name": "status", "in": "query",
		"schema": map[string]any{"type": "string", "enum": []any{"active", "archived"}, "default": "active"},
	})
	return o
}

// paginated is a list operation that accepts pageSize/pageToken.
func paginated(tagName, summary, schema string) map[string]any {
	o := op(tagName, summary, "", okResp(summary, schema))
	o["parameters"] = []any{
		map[string]any{"name": "pageSize", "in": "query", "schema": map[string]any{"type": "integer"}},
		map[string]any{"name": "pageToken", "in": "query", "schema": map[string]any{"type": "string"}},
	}
	return o
}

func op(tagName, summary string, body string, ok map[string]any) map[string]any {
	o := map[string]any{
		"tags":    []any{tagName},
		"summary": summary,
		"responses": map[string]any{
			"200": ok,
			"400": errRef("invalid_argument"),
			"401": errRef("unauthenticated"),
		},
	}
	if body != "" {
		o["requestBody"] = map[string]any{
			"required": true,
			"content":  map[string]any{"application/json": map[string]any{"schema": ref(body)}},
		}
	}
	return o
}

func okResp(desc, schema string) map[string]any {
	content := map[string]any{}
	if schema != "" {
		content["application/json"] = map[string]any{"schema": ref(schema)}
	}
	return map[string]any{"description": desc, "content": content}
}

func noContent(desc string) map[string]any {
	return map[string]any{"description": desc}
}

func errRef(name string) map[string]any {
	return map[string]any{
		"description": name,
		"content":     map[string]any{"application/json": map[string]any{"schema": ref("Error")}},
	}
}

func ref(schema string) map[string]any {
	if strings.HasPrefix(schema, "[]") {
		return map[string]any{"type": "array", "items": ref(strings.TrimPrefix(schema, "[]"))}
	}
	return map[string]any{"$ref": "#/components/schemas/" + schema}
}

func idParam() map[string]any {
	return map[string]any{
		"name": "id", "in": "path", "required": true,
		"schema": map[string]any{"type": "string"},
	}
}

func paths() map[string]any {
	return map[string]any{
		"/api/auth/signup": map[string]any{
			"post": op("auth", "Create an account and receive tokens", "SignupRequest", okResp("Tokens", "AuthResponse")),
		},
		"/api/auth/login": map[string]any{
			"post": op("auth", "Log in and receive tokens", "LoginRequest", okResp("Tokens", "AuthResponse")),
		},
		"/api/auth/refresh": map[string]any{
			"post": op("auth", "Rotate an access token", "RefreshRequest", okResp("Tokens", "AuthResponse")),
		},
		"/api/me/profile": map[string]any{
			"get": op("settings", "Read the profile", "", okResp("Profile", "ProfileResponse")),
			"put": op("settings", "Update the profile", "ReqProfile", okResp("Profile", "ProfileResponse")),
		},
		"/api/me/password": map[string]any{
			"post": op("settings", "Change the password", "ReqPassword", okResp("Tokens", "AuthResponse")),
		},
		"/api/me/logout-all": map[string]any{
			"post": op("settings", "Revoke all sessions", "", okResp("Result", "BulkResult")),
		},
		"/api/me/avatar": map[string]any{
			"post": map[string]any{
				"tags": []any{"settings"}, "summary": "Upload an avatar (multipart 'file')",
				"responses": map[string]any{"201": okResp("Profile", "ProfileResponse"), "400": errRef("invalid_argument"), "401": errRef("unauthenticated")},
			},
		},
		"/api/me/keys": map[string]any{
			"get":  op("settings", "List API keys (masked)", "", okResp("Keys", "[]UserKey")),
			"post": op("settings", "Create an API key (plaintext shown once)", "ReqCreateKey", okResp("Key", "CreatedUserKey")),
		},
		"/api/me/keys/{id}": map[string]any{
			"delete": map[string]any{
				"tags": []any{"settings"}, "summary": "Revoke an API key",
				"parameters": []any{idParam()},
				"responses":  map[string]any{"204": noContent("Revoked"), "404": errRef("not_found"), "401": errRef("unauthenticated")},
			},
		},
		"/api/statement-mappings": map[string]any{
			"get":  op("settings", "List saved statement mappings (newest first)", "", okResp("Mappings", "ListStatementMappings")),
			"post": op("settings", "Save a statement mapping (201 created, 200 replaced by name)", "ReqStatementMapping", okResp("Mapping", "StatementMapping")),
		},
		"/api/statement-mappings/{id}": map[string]any{
			"delete": map[string]any{
				"tags": []any{"settings"}, "summary": "Delete a saved statement mapping",
				"parameters": []any{idParam()},
				"responses":  map[string]any{"204": noContent("Deleted"), "404": errRef("not_found"), "401": errRef("unauthenticated")},
			},
		},
		"/api/accounts": map[string]any{
			"get":  listAccountsOp(),
			"post": op("accounts", "Create an account", "ReqAccount", okResp("Account", "Account")),
		},
		"/api/accounts/{id}": map[string]any{
			"get": map[string]any{
				"tags": []any{"accounts"}, "summary": "Get one account",
				"description": "Reads the account whether it is active or archived, so its own page can be opened.",
				"parameters":  []any{idParam()},
				"responses":   map[string]any{"200": okResp("Account", "Account"), "404": errRef("not_found"), "401": errRef("unauthenticated")},
			},
			"put": map[string]any{
				"tags": []any{"accounts"}, "summary": "Update an account",
				"parameters":  []any{idParam()},
				"requestBody": map[string]any{"required": true, "content": map[string]any{"application/json": map[string]any{"schema": ref("ReqAccount")}}},
				"responses":   map[string]any{"200": okResp("Account", "Account"), "404": errRef("not_found"), "401": errRef("unauthenticated")},
			},
			"delete": map[string]any{
				"tags": []any{"accounts"}, "summary": "Delete an archived account",
				"description": "Only an archived account can be deleted; an active account answers 409 so a live ledger cannot be erased in one step.",
				"parameters":  []any{idParam()},
				"responses":   map[string]any{"204": noContent("Deleted"), "404": errRef("not_found"), "409": errRef("conflict"), "401": errRef("unauthenticated")},
			},
		},
		"/api/accounts/{id}/archive": map[string]any{
			"post": map[string]any{
				"tags": []any{"accounts"}, "summary": "Archive an account",
				"description": "The account leaves balances, net worth and the sidebar; its transactions stay and it remains readable by id.",
				"parameters":  []any{idParam()},
				"responses":   map[string]any{"200": okResp("Account", "Account"), "404": errRef("not_found"), "409": errRef("conflict"), "401": errRef("unauthenticated")},
			},
		},
		"/api/accounts/{id}/restore": map[string]any{
			"post": map[string]any{
				"tags": []any{"accounts"}, "summary": "Restore an archived account",
				"parameters": []any{idParam()},
				"responses":  map[string]any{"200": okResp("Account", "Account"), "404": errRef("not_found"), "409": errRef("conflict"), "401": errRef("unauthenticated")},
			},
		},
		"/api/categories": map[string]any{
			"get":    op("categories", "List categories (cursor paginated)", "", okResp("Categories", "ListCategories")),
			"post":   op("categories", "Create categories", "ReqCategoriesCreate", okResp("Result", "BulkResult")),
			"put":    op("categories", "Update categories", "ReqCategoriesUpdate", okResp("Result", "BulkResult")),
			"delete": op("categories", "Delete categories", "ReqCategoriesDelete", okResp("Result", "BulkResult")),
		},
		"/api/categories/{id}/budget": map[string]any{
			"put": map[string]any{
				"tags": []any{"categories"}, "summary": "Set or clear a category's recurring monthly budget (0 clears it)",
				"parameters": []any{idParam()},
				"requestBody": map[string]any{"required": true, "content": map[string]any{
					"application/json": map[string]any{"schema": ref("ReqCategoryBudget")}}},
				"responses": map[string]any{"200": okResp("Category", "Category"), "400": errRef("invalid_argument"), "404": errRef("not_found"), "401": errRef("unauthenticated")},
			},
		},
		"/api/transactions": map[string]any{
			"get":    op("transactions", "List transactions", "", okResp("Transactions", "ListTransactions")),
			"post":   op("transactions", "Create transactions", "ReqTransactions", okResp("Result", "BulkResult")),
			"put":    op("transactions", "Update transactions", "ReqTransactions", okResp("Result", "BulkResult")),
			"delete": op("transactions", "Delete transactions", "ReqTransactionIDs", okResp("Result", "BulkResult")),
		},
		"/api/transfer-links": map[string]any{
			"post":   op("transactions", "Link transfer debit/credit pairs", "ReqTransfer", okResp("Result", "BulkResult")),
			"delete": op("transactions", "Unlink transfers", "ReqTransfer", okResp("Result", "BulkResult")),
		},
		"/api/transfer-links/counterpart": map[string]any{
			"post": op("transactions", "Create the missing side of a transfer", "ReqCounterpart", okResp("Counterpart", "TransferCounterpart")),
		},
		"/api/rules": map[string]any{
			"get":  paginated("rules", "List rules", "ListRules"),
			"post": op("rules", "Create a rule", "ReqRule", okResp("Rule", "Rule")),
		},
		"/api/rules/{id}": map[string]any{
			"put": map[string]any{
				"tags": []any{"rules"}, "summary": "Update a rule",
				"parameters":  []any{idParam()},
				"requestBody": map[string]any{"required": true, "content": map[string]any{"application/json": map[string]any{"schema": ref("ReqRule")}}},
				"responses":   map[string]any{"200": okResp("Rule", "Rule"), "404": errRef("not_found"), "401": errRef("unauthenticated")},
			},
			"delete": map[string]any{
				"tags": []any{"rules"}, "summary": "Delete a rule",
				"parameters": []any{idParam()},
				"responses":  map[string]any{"204": noContent("Deleted"), "404": errRef("not_found"), "401": errRef("unauthenticated")},
			},
		},
		"/api/rules/preview": map[string]any{
			"post": op("rules", "Preview matching transactions", "ReqPreview", okResp("Matches", "ListPreview")),
		},
		"/api/rules/{id}/run": map[string]any{
			"post": map[string]any{
				"tags": []any{"rules"}, "summary": "Apply a rule to existing transactions",
				"parameters": []any{idParam()},
				"responses":  map[string]any{"200": okResp("Run summary", "RuleRun"), "404": errRef("not_found"), "401": errRef("unauthenticated")},
			},
		},
		"/api/dashboard": map[string]any{
			"get": op("analytics", "Dashboard totals and accounts", "", okResp("Dashboard", "Dashboard")),
		},
		"/api/spending": map[string]any{
			"get": map[string]any{
				"tags": []any{"analytics"}, "summary": "Spending buckets and category totals",
				"parameters": []any{
					map[string]any{"name": "range", "in": "query", "schema": map[string]any{"type": "string", "enum": []any{"7D", "1M", "6M", "1Y"}}},
					map[string]any{"name": "from", "in": "query", "schema": map[string]any{"type": "string", "format": "date"}},
					map[string]any{"name": "to", "in": "query", "schema": map[string]any{"type": "string", "format": "date"}},
					map[string]any{"name": "accountId", "in": "query", "schema": map[string]any{"type": "string"}},
				},
				"responses": map[string]any{"200": okResp("Spending", "Spending"), "401": errRef("unauthenticated")},
			},
		},
	}
}

func components() map[string]any {
	s := map[string]any{
		"Error": obj(map[string]any{
			"code":    map[string]any{"type": "string"},
			"message": map[string]any{"type": "string"},
		}),
		"AccountType":     map[string]any{"type": "string", "enum": []any{"CURRENT", "SAVINGS", "LOAN", "CREDIT_CARD"}},
		"TransactionType": map[string]any{"type": "string", "enum": []any{"DEBIT", "CREDIT"}},
		"Account": obj(map[string]any{
			"id": str(), "bankName": str(), "nickname": str(),
			"balance": map[string]any{"type": "number"},
			"type":    ref("AccountType"), "endingNumbers": nullable(str()),
			"createdAt":   map[string]any{"type": "string", "format": "date-time"},
			"archivedAt":  map[string]any{"type": "string", "format": "date-time", "nullable": true},
			"totalCredit": map[string]any{"type": "number"},
			"totalDebit":  map[string]any{"type": "number"},
		}),
		"ReqAccount": obj(map[string]any{
			"id": str(), "bankName": str(), "nickname": str(),
			"endingNumbers": str(), "type": ref("AccountType"),
		}),
		"ListAccounts": obj(map[string]any{"accounts": ref("[]Account"), "nextPageToken": str()}),
		"Transaction": obj(map[string]any{
			"id": str(), "name": str(), "amount": map[string]any{"type": "number"},
			"type": ref("TransactionType"), "occurredAt": str(), "accountId": str(),
			"createdAt": str(), "linkedTransferId": str(),
			"categoryIds": nullable(map[string]any{"type": "array", "items": str()}),
			"refNo":       str(),
		}),
		"ListTransactions": obj(map[string]any{
			"transactions":  ref("[]Transaction"),
			"nextPageToken": str(), "totalCount": map[string]any{"type": "integer"},
		}),
		"BulkResult": obj(map[string]any{
			"success": map[string]any{"type": "boolean"}, "message": str(),
			"failedIds": map[string]any{"type": "array", "items": str()},
			"skipped":   map[string]any{"type": "integer"},
		}),
		"Category": obj(map[string]any{
			"id": str(), "name": str(), "monthlyBudget": map[string]any{"type": "number"}, "createdAt": str(),
		}),
		"ReqCategoryBudget": obj(map[string]any{"monthlyBudget": map[string]any{"type": "number"}}),
		"ListCategories": obj(map[string]any{
			"categories": ref("[]Category"), "nextPageToken": str(),
		}),
		"RuleCondition": obj(map[string]any{
			"matchField": map[string]any{"type": "string", "enum": []any{"NAME", "AMOUNT", "TYPE", "CATEGORY", "ACCOUNT"}},
			"operator":   map[string]any{"type": "string", "enum": []any{"CONTAINS", "STARTS_WITH", "ENDS_WITH", "EQUALS", "GREATER_THAN", "LESS_THAN", "REGEX"}},
			"pattern":    str(),
		}),
		"RuleAction": obj(map[string]any{
			"setName":       str(),
			"setNameOp":     map[string]any{"type": "string", "enum": []any{"RENAME", "ADD_PREFIX", "ADD_SUFFIX"}},
			"setCategoryId": str(), "setTransferAccountId": str(),
		}),
		"Rule": obj(map[string]any{
			"id": str(), "name": str(), "priority": map[string]any{"type": "integer"},
			"logic":      map[string]any{"type": "string", "enum": []any{"OR", "AND"}},
			"conditions": ref("[]RuleCondition"), "actions": ref("[]RuleAction"),
			"createdAt": str(),
		}),
		"ListRules": obj(map[string]any{"rules": ref("[]Rule"), "nextPageToken": str()}),
		"ReqRule": obj(map[string]any{
			"name": str(), "priority": map[string]any{"type": "integer"},
			"logic":      map[string]any{"type": "string", "enum": []any{"OR", "AND"}},
			"conditions": ref("[]RuleCondition"), "actions": ref("[]RuleAction"),
		}),
		"ReqPreview": obj(map[string]any{
			"logic":      map[string]any{"type": "string", "enum": []any{"OR", "AND"}},
			"conditions": ref("[]RuleCondition"), "limit": map[string]any{"type": "integer"},
		}),
		"PreviewTxn": obj(map[string]any{
			"name": str(), "amount": map[string]any{"type": "number"}, "type": str(),
			"accountId": str(), "categoryIds": ref("[]Category"), "occurredAt": str(),
		}),
		"ListPreview": obj(map[string]any{"transactions": map[string]any{"type": "array", "items": ref("PreviewTxn")}}),
		"RuleRun": obj(map[string]any{
			"updated": map[string]any{"type": "integer"}, "matched": map[string]any{"type": "integer"},
			"linked": map[string]any{"type": "integer"}, "created": map[string]any{"type": "integer"},
		}),
		"Dashboard": obj(map[string]any{
			"totalBalance":  map[string]any{"type": "number"},
			"totalIncome":   map[string]any{"type": "number"},
			"totalExpenses": map[string]any{"type": "number"},
			"cash":          map[string]any{"type": "number"},
			"savings":       map[string]any{"type": "number"},
			"debt":          map[string]any{"type": "number"},
			"accounts":      ref("[]Account"),
			"month":         ref("DashboardMonth"),
			"recent":        ref("[]Transaction"),
			"recentTotal":   map[string]any{"type": "number"},
		}),
		"DashboardMonth": obj(map[string]any{
			"label":            str(),
			"from":             str(),
			"to":               str(),
			"daysLeft":         map[string]any{"type": "integer"},
			"income":           map[string]any{"type": "number"},
			"expenses":         map[string]any{"type": "number"},
			"net":              map[string]any{"type": "number"},
			"averagePerDay":    map[string]any{"type": "number"},
			"previousLabel":    str(),
			"previousExpenses": map[string]any{"type": "number"},
			"expenseChangePct": map[string]any{"type": "number"},
			"topCategory":      ref("DashboardTopCategory"),
			"peakBucket":       ref("SpendingBucket"),
			"budget":           ref("DashboardBudget"),
			"buckets":          map[string]any{"type": "array", "items": ref("SpendingBucket")},
		}),
		"DashboardBudget": obj(map[string]any{
			"planned":    map[string]any{"type": "number"},
			"spent":      map[string]any{"type": "number"},
			"left":       map[string]any{"type": "number"},
			"used":       map[string]any{"type": "number"},
			"hasBudgets": map[string]any{"type": "boolean"},
			"overCount":  map[string]any{"type": "integer"},
		}),
		"DashboardTopCategory": obj(map[string]any{
			"name":   str(),
			"amount": map[string]any{"type": "number"},
			"share":  map[string]any{"type": "number"},
		}),
		"SpendingBucket": obj(map[string]any{
			"key": str(), "label": str(), "amount": map[string]any{"type": "number"},
		}),
		"SpendingCategory": obj(map[string]any{
			"id": str(), "name": str(),
			"debit": map[string]any{"type": "number"}, "credit": map[string]any{"type": "number"},
			"net": map[string]any{"type": "number"},
		}),
		"Spending": obj(map[string]any{
			"buckets":    map[string]any{"type": "array", "items": ref("SpendingBucket")},
			"categories": map[string]any{"type": "array", "items": ref("SpendingCategory")},
		}),
		"AuthResponse": obj(map[string]any{
			"accessToken": str(), "refreshToken": str(), "userId": str(),
			"email": str(), "name": str(),
		}),
		"SignupRequest":  obj(map[string]any{"email": str(), "password": str(), "name": str()}),
		"LoginRequest":   obj(map[string]any{"email": str(), "password": str()}),
		"RefreshRequest": obj(map[string]any{"refreshToken": str()}),
		"ProfileResponse": obj(map[string]any{
			"userId": str(), "name": str(), "email": str(), "avatarUrl": str(),
		}),
		"ReqProfile":  obj(map[string]any{"name": str(), "email": str(), "avatarUrl": str()}),
		"ReqPassword": obj(map[string]any{"currentPassword": str(), "newPassword": str()}),
		"UserKey": obj(map[string]any{
			"id": str(), "name": str(), "keyPrefix": str(), "createdAt": str(),
			"expiresAt": nullable(str()), "lastUsedAt": nullable(str()),
			"scope": map[string]any{"type": "string", "enum": []any{"read", "read_write"}},
		}),
		"CreatedUserKey": obj(map[string]any{
			"id": str(), "name": str(), "key": str(), "keyPrefix": str(),
			"createdAt": str(), "expiresAt": nullable(str()),
			"lastUsedAt": nullable(str()),
			"scope":      map[string]any{"type": "string", "enum": []any{"read", "read_write"}},
		}),
		"ReqCreateKey": obj(map[string]any{
			"name": str(), "expiresInDays": map[string]any{"type": "integer"},
			"scope": map[string]any{"type": "string", "enum": []any{"read", "read_write"}},
		}),
		"StatementMapping": obj(map[string]any{
			"id": str(), "name": str(),
			"spec":      map[string]any{"type": "object"},
			"createdAt": str(), "updatedAt": str(),
		}),
		"ReqStatementMapping": obj(map[string]any{
			"name": str(), "spec": map[string]any{"type": "object"},
		}),
		"ListStatementMappings": obj(map[string]any{"mappings": ref("[]StatementMapping")}),
		"ReqTransactions": obj(map[string]any{
			"transactions": map[string]any{"type": "array", "items": ref("TransactionInput")},
		}),
		"ReqTransactionIDs": obj(map[string]any{"ids": map[string]any{"type": "array", "items": str()}}),
		"TransactionInput": obj(map[string]any{
			"id": str(), "name": str(), "amount": map[string]any{"type": "number"},
			"type": ref("TransactionType"), "occurredAt": map[string]any{},
			"accountId": str(), "categoryIds": ref("[]Category"), "externalId": str(), "refNo": str(),
		}),
		"ReqCategoriesCreate": obj(map[string]any{
			"categories": map[string]any{"type": "array", "items": obj(map[string]any{
				"name": str(), "monthlyBudget": map[string]any{"type": "number"},
			})},
		}),
		"ReqCategoriesUpdate": obj(map[string]any{
			"categories": map[string]any{"type": "array", "items": obj(map[string]any{
				"id": str(), "name": str(), "monthlyBudget": map[string]any{"type": "number", "nullable": true},
			})},
		}),
		"ReqCategoriesDelete": obj(map[string]any{"ids": map[string]any{"type": "array", "items": str()}}),
		"ReqTransfer": obj(map[string]any{
			"ids": map[string]any{"type": "array", "items": str()},
			"links": map[string]any{"type": "array", "items": obj(map[string]any{
				"debitTransactionId": str(), "creditTransactionId": str(),
			})},
		}),
		"ReqCounterpart":      obj(map[string]any{"transactionId": str(), "toAccountId": str()}),
		"TransferCounterpart": obj(map[string]any{"debitTransactionId": str(), "creditTransactionId": str()}),
	}
	return map[string]any{
		"schemas":         s,
		"securitySchemes": map[string]any{"bearer_auth": map[string]any{"type": "http", "scheme": "bearer", "bearerFormat": "JWT"}},
	}
}

func obj(props map[string]any) map[string]any {
	return map[string]any{"type": "object", "properties": props}
}

func str() map[string]any { return map[string]any{"type": "string"} }

func nullable(schema map[string]any) map[string]any {
	if _, ok := schema["$ref"]; ok {
		return map[string]any{"allOf": []any{schema}, "nullable": true}
	}
	out := map[string]any{}
	for k, v := range schema {
		out[k] = v
	}
	out["nullable"] = true
	return out
}
