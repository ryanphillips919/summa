# Invoice request flow

This guide follows an invoice request through Summa's Chi routes, Go handlers, SQLc queries, SQLite, and templ views. It covers opening an invoice, adding a line, and posting an invoice.

> **Version:** This guide describes commit [`ec9acdf`](https://capstone.cs.utah.edu/summa/summa/-/commit/ec9acdf065c457f9e040ac27c68ebc0a787b5c98) on `feature/collaborative-invoicing`.

This version of the app creates a temporary database on startup and removes it during normal cleanup. Invoices entered while running the app are not expected to survive a restart.

## Where to start

| Location | Purpose |
| --- | --- |
| [`invoices.go`](../invoices.go) | Invoice route registration and HTTP handlers. |
| [`views/invoices.templ`](../views/invoices.templ) | Invoice list and detail page templates. |
| [`internal/db/queries/invoices.sql`](../internal/db/queries/invoices.sql) | Invoice queries, including the list query with customer names and totals. |
| [`internal/db/queries/invoice_lines.sql`](../internal/db/queries/invoice_lines.sql) | Invoice line queries and amount checks. |
| [`internal/invoicing/service.go`](../internal/invoicing/service.go) | Invoice posting and transaction coordination. |
| [`internal/ledger/ledger.go`](../internal/ledger/ledger.go) | Ledger transaction and entry creation. |
| [`invoices_test.go`](../invoices_test.go) | Tests for the invoice workflow. |

## Request lifecycle

```mermaid
sequenceDiagram
    participant Browser
    participant Chi as Chi router
    participant Handler as Go handler
    participant SQLc
    participant SQLite

    Browser->>Chi: GET invoice page
    Chi->>Handler: Match route and call handler
    Handler->>SQLc: Request invoice data
    SQLc->>SQLite: Execute SQL
    SQLite-->>SQLc: Rows
    SQLc-->>Handler: Values
    Handler->>Handler: Render HTML with templ
    Handler-->>Browser: HTTP response with HTML
```

An HTTP request has a method and a URL. Chi matches those to a route and invokes a handler. The handler reads request data, calls generated queries or other application code, and writes a response. For a page request, a templ component renders HTML. For a successful form submission, the handler can redirect the browser to a page showing the result.

The application mounts the invoice router at `/invoices`. Within that router, the routes are:

```go
r.Get("/", a.invoiceHandler)
r.Post("/", a.invoiceCreateHandler)
r.Get("/{id}", a.invoiceDetailsHandler)
r.Post("/{id}/lines", a.invoiceLineCreateHandler)
r.Post("/{id}/post", a.invoicePostHandler)
```

For example, combining the mount path with `/{id}` gives `/invoices/42`. The `{id}` portion is a route parameter, which the handler retrieves with `chi.URLParam(r, "id")`. Chi handles routing; invoice validation, database access, and accounting behavior live in the handler and the code it calls.

### Handler arguments

The invoice detail handler has the following shape:

```go
func (a *App) invoiceDetailsHandler(w http.ResponseWriter, r *http.Request)
```

- `a` is the application receiver. The handler uses it to access fields such as the SQLc queries and organization ID.
- `w` is the response writer. The handler uses it to send HTML, an error, or a redirect.
- `r` contains the incoming request, including its URL, form data, and context.

The handler passes `r.Context()` to database calls. This allows request cancellation and deadlines to propagate to operations that support them. A context does not create a database transaction.

## Opening an invoice

```mermaid
sequenceDiagram
    participant Browser
    participant Chi as Chi router
    participant Handler as Detail handler
    participant SQLc
    participant SQLite

    Browser->>Chi: GET /invoices/42
    Chi->>Handler: Call detail handler
    Handler->>Handler: Parse and validate invoice ID
    Handler->>SQLc: GetInvoiceDetails
    SQLc->>SQLite: Query invoice, customer and total
    SQLite-->>SQLc: Summary row
    SQLc-->>Handler: Invoice summary
    Handler->>SQLc: ListInvoiceLines
    SQLc->>SQLite: Query invoice lines
    SQLite-->>SQLc: Line rows
    SQLc-->>Handler: Invoice lines
    Handler->>SQLc: ListAccounts
    SQLc->>SQLite: Query organization accounts
    SQLite-->>SQLc: Account rows
    SQLc-->>Handler: Accounts
    Handler->>Handler: Render page with templ
    Handler-->>Browser: HTTP response with HTML
```

The detail handler retrieves the `id` route parameter and parses it as a base-ten, signed 64-bit integer:

```go
id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
if err != nil || id <= 0 {
    http.Error(w, "Invalid invoice.", http.StatusBadRequest)
    return
}
```

If parsing fails or the ID is not positive, the handler returns HTTP 400. Otherwise, it calls `GetInvoiceDetails` with the invoice ID and application organization ID. That query joins the customer and calculates the invoice total, returning a single summary row. A missing row produces HTTP 404; another lookup failure is logged and produces HTTP 500.

The handler then calls `ListInvoiceLines` and `ListAccounts` as separate queries. It passes the summary, lines, and accounts to `views.InvoiceDetailsPage` and renders the component to the response writer. The sequence diagram shows the successful path; each database call can also return an error.

The handler makes these reads separately, so concurrent writes can change the data between queries.

## Adding a line

```mermaid
sequenceDiagram
    participant Browser
    participant Chi as Chi router
    participant Handler as Line handler
    participant SQLc
    participant SQLite

    Browser->>Chi: POST invoice line form
    Chi->>Handler: Call line handler
    Handler->>Handler: Parse and validate form
    Handler->>SQLc: CreateInvoiceLine
    SQLc->>SQLite: Attempt insert
    SQLite-->>SQLc: Inserted line
    SQLc-->>Handler: Created line
    Handler-->>Browser: 303 See Other with invoice URL
    Browser->>Chi: GET invoice page
    Note over Browser,Chi: Detail handler reloads the page
```

The line-creation handler parses the invoice ID and submitted form. It reads the description, quantity, and unit price, then performs input checks before calling `CreateInvoiceLine`.

The handler trims whitespace from the description and requires it to be nonempty. Quantity is parsed as a positive 64-bit integer, so fractional quantities are not accepted.

### Unit price in cents

The form submits price as text. The handler splits the value at the decimal point, validates the pieces, pads the fractional part to two digits, concatenates the parts, and parses the result as integer cents. For example:

| Form value | Result |
| --- | --- |
| `12` | `1200` cents |
| `12.5` | `1250` cents |
| `12.50` | `1250` cents |
| `.50` or `12.` | Rejected |
| `12.345` | Rejected: more than two fractional digits |

A zero price is accepted. The handler avoids converting the price through a floating-point number. The final integer parse fails if the value is too large to fit.

### Writing the line

The handler calls the SQLc-generated `CreateInvoiceLine` method with the request context and parameters containing the organization, invoice, description, quantity, and price in cents. It discards the returned value with Go's blank identifier (`_`) and checks the error.

The query checks for invalid quantity or price and guards against overflowing the line amount or invoice total. The multiplication check compares quantity with the maximum 64-bit integer divided by the positive unit price. The total check compares the existing total with the maximum minus the new line amount.

When the generated method returns `sql.ErrNoRows`, the handler sends HTTP 409 with a message listing several possible causes. Other errors are logged and result in HTTP 500. On success, the handler returns HTTP 303 with the invoice URL; the browser follows the redirect with a GET request to reload the page.

This Post/Redirect/Get flow helps avoid repeating the form submission on a normal page refresh. It is not, by itself, a guarantee against duplicate requests.

## Posting an invoice

```mermaid
sequenceDiagram
    participant Browser
    participant Chi as Chi router
    participant Handler as Post handler
    participant Service as PostInvoice
    participant Ledger as ledger.PostInTx
    participant SQLite

    Browser->>Chi: POST selected account IDs
    Chi->>Handler: Call post handler
    Handler->>Handler: Parse invoice and account IDs
    Handler->>Service: PostInvoice(invoice and account IDs)
    Service->>SQLite: Begin transaction; load invoice, total and accounts
    SQLite-->>Service: Data or error
    alt Valid invoice and accounts; writes succeed
        Service->>Ledger: PostInTx(debit receivable, credit revenue)
        Ledger->>SQLite: Insert transaction and two entries
        SQLite-->>Ledger: Transaction ID
        Ledger-->>Service: Ledger transaction
        Service->>SQLite: Link invoice to transaction
        Service->>SQLite: Commit transaction
        Service-->>Handler: Success
        Handler-->>Browser: 303 to invoice page
    else Validation or database error
        Service->>SQLite: Roll back if transaction started
        Service-->>Handler: Error
        Handler-->>Browser: 400 Bad Request
    end
```

The post handler reads the invoice ID and two form fields: `receivable_account_id` and `revenue_account_id`. It parses each account ID and requires it to be positive, then passes the request context, SQL database handle, organization ID, invoice ID, and selected account IDs to `invoicing.PostInvoice`.

Parsing a positive ID establishes the input's format. The posting service then loads each account scoped to the organization and checks that the selected receivable account has type `asset` and the selected revenue account has type `revenue`.

The service starts a SQLite transaction and calls `ledger.PostInTx`, which inserts a row in `transactions` and two rows in `entries`. It then links the invoice to the ledger transaction and commits. If a step fails, the transaction is rolled back, so the ledger entries and invoice link are saved together or not at all.

**Current limitation:** `asset` includes Cash, Inventory, Equipment, and Accounts Receivable in the sample data. The selector and service therefore allow an unpaid invoice to be posted to a non-receivable asset. An account classification or explicit receivable-account configuration is needed to enforce the intended distinction.

For a simple $200 invoice, the intended accounting entry is a $200 debit to accounts receivable and a $200 credit to revenue. The handler passes one revenue account ID for the whole invoice; it does not choose an account per line.

When the posting service reports an error, the handler logs it and responds with HTTP 400. On success, it redirects to the invoice page with HTTP 303.

## Invoice list query

`ListInvoicesWithCustomers` joins invoices to customers and left-joins invoice lines. The customer join matches the customer ID and organization ID. The left join retains invoices with no lines.

The query calculates each total by summing line quantity multiplied by unit price in cents. `COALESCE` supplies zero for an empty sum, and the query casts the total as an integer. It filters by organization, groups by invoice ID, and orders by issue date and then ID, both descending.

The `:many` SQLc annotation indicates that the generated query method returns multiple rows. The generated Go file defines the actual result types.

## Generated code and tests

SQLc generates Go methods and types from the handwritten SQL in `internal/db/queries`. templ generates Go code from `.templ` components. Make changes to the corresponding source and regenerate the generated files according to the project's tooling.

`invoices_test.go` covers draft and line behavior, posting and ledger entries, duplicate posting, rejection of a foreign account, and access to another organization's invoice. These tests use HTTP test requests and a temporary database.

## Scope and follow-up

This implementation connects invoice detail, line creation, and posting to the interface. It does not provide complete draft editing, multiple revenue accounts per invoice, invoice-specific payments, real-time presence, or concurrent-edit conflict resolution.

The post request does not carry a reviewed draft version, so another user can add a line after the page loads and before it is posted. The posting service uses the then-current database total. There is no database trigger protecting existing posted invoice lines from direct updates or deletes; the form and line-insert query only protect the paths they handle.

Organization-scoped query parameters are useful, but they do not by themselves establish complete authentication or authorization.
