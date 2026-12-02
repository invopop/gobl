## Added

- `net`: `WithRequest` binds a request token to an HTTP method and URL with the optional `htm` and `htu` claims of RFC 9449. `Client.VerifyToken` and `Client.VerifyAuthorization` take it as the request to check them against, and reject a token whose claims do not match it.
