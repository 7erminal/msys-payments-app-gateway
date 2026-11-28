# Trace integration investigation

## Pinned source

`go-common/` is copied without edits from `7erminal/msys_mobilization_gateway`, commit `a79a370ee178066e3f5a163ce69f0813cb6b249c`, paths `go-common/go.mod`, `go-common/README.md`, `go-common/trace/trace.go`, and `go-common/trace/trace_test.go`. The Git blob hashes were compared with the GitHub API for that commit. The module is `github.com/msys/go-common` and declares Go 1.22. Its dependency is `github.com/google/uuid v1.6.0`. The gateway module also declares Go 1.22, so the requested version-bump commit is not applicable; the existing CI setup step still declares Go 1.20, and the actual build occurs over SSH on a separate server.

The pinned trace API includes `SanitizeHeader`, `NewID`, `WithIDs`, `FromContext`, `WithState`, `FromState`, `Logger`, `ApplyToHeader`, `ApplyToRequest`, `StandardError`, `Recover`, `ClassifyError`, `AccessLog`, and `StripInternalHeaders`. It does not export `Sanitize`, `Resolve`, `With`, `From`, `SetResponseHeaders`, `Detached`, `Forwarder`, or queue-metadata helpers. Its `Recover` logs the panic value and writes a 500 unconditionally; `AccessLog` emits a different schema and is subject to the configured slog level; `ApplyToHeader` and `ApplyToRequest` do not remove a pre-existing session header when the validated session is empty. These helpers cannot be used unconditionally for the approved contract. The copied upstream README describes that upstream project and is not evidence that this checkout has a `go.work` or a configured `replace` directive.

Beego v2.3.8's `ControllerRegister.serveHttp` defers its configured `RecoverFunc`; the default is non-nil, and `ErrAbort` is handled specially. Therefore an outer HTTP wrapper alone does not establish recovery behavior. The needed integration must account for Beego recovery and verify behavior in tests.

## Privacy finding: database

The following methods assemble JSON from the complete inbound `Request.Header` and `Input.RequestBody` and assign it to `models.Api_requests.Request` before inserting. Depending on the actual request, that may include Authorization and cookies, access/refresh tokens, passwords or PINs, phone/account numbers, or other personal and financial information. The code does not restrict these fields. This is a code-path finding; it does not establish which requests were actually stored or whether individual inserts succeeded. Some methods also update `RequestResponse`, potentially persisting response data. `PhoneNumber`, request type and timestamps are also stored. Column declarations and schema versions may affect insert/truncation behavior; see `models/api_requests.go` and `database/migrations/20250720_163922_api_requests.go`.

- `controllers/agent_api_requests.go`: GetUserDetails (46), Deposit (211), ListAccountLoans (454), LoanRepayment (551), GetAgentTransactions (810), AccountBalance (1008), ListAccountDetails (1146).
- `controllers/api_requests.go`: GetCorporatives (76), GetCustomerDetails (193), GetCustomerAccounts (409), RegisterAccount (716), GetCustomerAccountHistory (903), GetBilTransactions (1030), GetCustomerAccountStatement (1164), NameInquiry (1346), AccountBalance (1450), ChangePassword (1575), ResetPin (1686), ResetCustomerPin (1790), UpdateCustomerPin (1907), ChangeCustomerPin (2043), GetPaymentMethods (2201), Deposit (2316), Withdrawal (2484), GetBundles (2668), BuyDataBundle (2794), BuyAirtime (3080), AccountQuery (3339), GhanaWaterAccountQuery (3450), PayDSTV (3560), PayGOTV (3811), PayECG (4068), PayWaterBill (4313), PayStartimesTvBill (4589), ValidateCustomer (4850).
- `controllers/auth_requests.go`: Register (221), RegisterUser (592). ResetPassword (472) builds and logs the full headers/body but stores the Username header as `Request` and `PhoneNumber` instead. The Login persistence block is commented out.
- `controllers/authless_requests.go`: GetCorporatives (41).
- `controllers/callback.go`: Callback (41), RequestMoneyCallback (186), TransferCallback (667), CheckTransactionStatus (776), UserTransactionCallback (866).

No automatic retention policy for these records was found in the application/configuration or migrations searched. A generic deletion function exists in `models/api_requests.go`; this does not establish production retention, backup, or external purge policies. Database behavior has not been changed.

## Existing application logging risk

Examples, not an exhaustive list of sensitive call sites:

- `middlewares/authorizationMiddleware.go:36-47,92-103`: raw Authorization and customer/user details.
- `controllers/api_functions/service_caller.go:38-65`: raw upstream response and request credentials; analogous response logging occurs throughout the service caller files. `controllers/api_functions/authenticationFunc.go:280-310` logs a token and response.
- `controllers/api_requests.go:94-116`, `controllers/auth_requests.go:597-647`, `controllers/callback.go:41-68`: full request/body and/or structs containing sensitive data can be logged; numerous similar calls exist in the controllers.
- `controllers/helpers/functions.go:52-67,167,960-1016` and `controllers/services/open_account.go:56`: customer details, identifiers and DTOs.
- `utils/logger.go`: forwards arbitrary caller-supplied text and request ID to Beego logs; callers format complete request and response structures, for example `controllers/api_requests.go:94` and `controllers/auth_requests.go:644`.
- `api/client.go:50-51`: enables httplib debug output and logs the request object, which can contain outbound headers, parameters and bodies.

These logs remain present until integration and a full sanitization audit are implemented.

## Request-header inventory

Explicit reads in application code: `AccountNumber`, `Authorization`, `ClientCode`, `ClientId`/`clientId`, `Network`, `Origin`, `PhoneNumber`, `SourceSystem`, `Username`. Full header maps are also read for persistence as described above. Framework-level reads may include additional HTTP/CORS headers; the list is not a complete inventory of Beego internals.

Explicit outbound `HeaderField` entries: `Authorization`, `ClientCode`/`clientCode`, `ClientId`/`clientId`, `PhoneNumber`, `RefreshToken`, `SourceSystem`/`sourceSystem`. HTTP header names are case-insensitive. Content-Type may be set by httplib. `Authorization` in `VerifyUserToken` is intentionally retained; `RefreshToken` is also sensitive. `ClientId`, `ClientCode`, `PhoneNumber`, `SourceSystem`, and `Username` can be identity/business context and downstream services may trust them: confirm intended trust boundaries before altering them. No application reads or sets of `X-User-*` or `X-Auth-*` were found.

Application response header setters include `Access-Control-Allow-Origin`, `Access-Control-Allow-Methods`, `Access-Control-Allow-Headers`, and `Access-Control-Allow-Credentials`; `main.go` also configures Beego's CORS filter and exposes `Content-Length`. No `X-Forwarded-*` handling or trace-ID propagation was found in this checkout. Deployment proxies may still set or trust headers, which cannot be established from the repository.
