# Change an order-line quantity

From the Go repository root, run the in-memory order desk with the default new quantity of 5 or choose a positive 32-bit integer.

```sh
go run ./examples/order-quantity
go run ./examples/order-quantity 12
```

The order desk loads a line with quantity 2. Its client submits the new quantity and the original `_secureDocRef`. The server reads the protected request, checks the row identity and version, saves the quantity and returns a fresh reference for the next revision. The three printed JSON documents show the client exchange.

Each launch starts from the same order and generates a random key for that process. To select a deployment key, set `TEAQL_SECURE_DOC_REF_KEY` to 32 random bytes encoded in standard Base64.
