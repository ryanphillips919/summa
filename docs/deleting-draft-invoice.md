# Deleting a draft invoice

A draft invoice can be deleted along with its line items. A posted invoice must remain in place because it is linked to a ledger transaction.

## What happens

1. The user confirms deletion on the invoice page. The handler passes the invoice and organization IDs to `DeleteDraft`.
2. `DeleteDraft` begins a database transaction and attempts to delete the invoice's lines. The query only matches lines belonging to a draft invoice in the specified organization.
3. It then attempts to delete the invoice, again requiring it to be an unposted invoice in that organization.
4. If the invoice was deleted, the service commits the transaction. If a query fails or the invoice cannot be deleted, the service returns an error and rolls back the transaction.
5. After a successful commit, the handler redirects the user to the invoice list. A commit error is returned to the handler rather than reported as a successful deletion.

The lines are deleted first because they reference the invoice through a foreign key. Both deletes belong to the same transaction, so if the invoice cannot be deleted, a rollback also undoes any line deletions from that transaction.

```mermaid
flowchart TD
    A["Begin transaction"] --> B["Delete lines for a draft invoice"]
    B -->|Query succeeds| C["Delete invoice if still a draft"]
    B -->|Query fails| R["Roll back transaction"]
    C -->|Invoice deleted| D["Commit transaction"]
    C -->|Not deleted or query fails| R
    D -->|Commit succeeds| E["Return success"]
    D -->|Commit fails| F["Return error"]
```

## What if the invoice was posted?

The draft-only conditions prevent the delete queries from matching a posted invoice. If posting and deletion compete, SQLite serializes the writes: one operation may wait or fail, but the transaction must not commit a posted invoice with only its lines removed. Posted-invoice database triggers provide an additional safeguard against modifying posted records through other paths.

The line-delete query can succeed while deleting zero rows, such as when the draft has no lines. The subsequent invoice delete determines whether an eligible draft was actually deleted.

> This describes the invoice implementation reviewed in December 2026. Check the current branch for changes to the implementation.
