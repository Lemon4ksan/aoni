# Changelog

## [0.7.1](https://github.com/Lemon4ksan/aoni/compare/v0.7.0...v0.7.1) (2026-12-20)


### Bug Fixes

* **ws:** return CloseError on Close frame instead of io.EOF ([#15](https://github.com/Lemon4ksan/aoni/issues/15)) ([23ab73f](https://github.com/Lemon4ksan/aoni/commit/23ab73fc34afc2119db6dc0a08a2a69a66afeb07))

## [0.7.0](https://github.com/Lemon4ksan/aoni/compare/v0.6.1...v0.7.0) (2026-10-17)


### Features

* adapt new go 1.27 features to speed up code ([f508bf3](https://github.com/Lemon4ksan/aoni/commit/f508bf3ef15ed7b43293c19822e563879180b98f))
* add RFC 9421 HTTP Message Signatures and RFC 9449 OAuth 2.0 DPoP ([897371f](https://github.com/Lemon4ksan/aoni/commit/897371f63a3da8b012e5ae294e6ca04e6f3c6308))
* add RFC 9842 compression dictionary transport ([fad6927](https://github.com/Lemon4ksan/aoni/commit/fad692731e66d2ca3bbe40a6324aef1e0d476e5b))
* **codegen,vortex:** introduce AST compiler, mock server, fuzzing armor, and architecture spec ([#9](https://github.com/Lemon4ksan/aoni/issues/9)) ([70f4d61](https://github.com/Lemon4ksan/aoni/commit/70f4d6102d545a4a22feae9062554f220474fb03))
* **cookie:** implement context-aware jar to support RFC 6265bis CHIPS ([434a99c](https://github.com/Lemon4ksan/aoni/commit/434a99cf4bc4bf89f64ab680d41ac562707c38a8))
* **core,fast,transport:** implement zero-alloc borrow engine, native h1engine and vectorized framing ([#12](https://github.com/Lemon4ksan/aoni/issues/12)) ([e13873d](https://github.com/Lemon4ksan/aoni/commit/e13873d029fb8185a4db82f50a2914dbe3acb12f))
* **core,netutil,security:** implement chromium network parity, io_uring, and foundation primitives ([7e9c208](https://github.com/Lemon4ksan/aoni/commit/7e9c20869e45dd46f2a818050d49838bf2c89da3))
* **dns,masque,tun:** implement RFC 8484 DoH wire format, MASQUE & TUN adapters ([#3](https://github.com/Lemon4ksan/aoni/issues/3)) ([fc57fa7](https://github.com/Lemon4ksan/aoni/commit/fc57fa70e3ebc7608f10ce94cfc87c33cb2dce35))
* **evasion:** expose WrapTLSClient and OverrideH2Settings for ([1350a4a](https://github.com/Lemon4ksan/aoni/commit/1350a4a99eac2701bf05fcac1f4bbc8f0798b8ff))
* **facade:** add top-level WithModifier and WithModifiers options ([8de0236](https://github.com/Lemon4ksan/aoni/commit/8de02362ff7e286213dfd39a6407b72022a48b5f))
* **facade:** export WithVar, WithVars, and Custom in root package ([3a21a86](https://github.com/Lemon4ksan/aoni/commit/3a21a86e30e920860c484b0b60239a98e0b32ddb))
* **fast:** native multi-protocol HTTP/2 & HTTP/3 support and full stress/chaos suite ([f096a4a](https://github.com/Lemon4ksan/aoni/commit/f096a4a6375f3c0c8eb548da777586417ada3525))
* **grpc:** add full bidirectional and client streaming support ([95c22ea](https://github.com/Lemon4ksan/aoni/commit/95c22eab8090a9e1fd9394db5d81d62ba7a57eca))
* **grpc:** implement native stealth gRPC engine, dynamic invoker, metadata helpers, and protoc plugin ([#5](https://github.com/Lemon4ksan/aoni/issues/5)) ([df7c6ea](https://github.com/Lemon4ksan/aoni/commit/df7c6ea7ffe82659018c0c9c108671c699b92241))
* implement universal C-ABI, dual-arch SIMD kernels, and WebTransport ([#13](https://github.com/Lemon4ksan/aoni/issues/13)) ([00d2b50](https://github.com/Lemon4ksan/aoni/commit/00d2b50bedf92b6daf60a60c28fe7c6fabb777b7))
* introduce Apple Foundation-grade network engine and protocol stack ([#11](https://github.com/Lemon4ksan/aoni/issues/11)) ([065426f](https://github.com/Lemon4ksan/aoni/commit/065426fdb3584aab68507697d765adf56b3cced3))
* **ipc:** adopt net/ipc and migrate netutil to urlkit from foundation ([c561e64](https://github.com/Lemon4ksan/aoni/commit/c561e648a0314046426cb79a9933c991e886975d))
* **modernize:** adapt aoni to mach v0.2.0, foundation, and seal ([5ae8acf](https://github.com/Lemon4ksan/aoni/commit/5ae8acf78a006bfaa5b226c444adbdb588376e86))
* **network:** implement Chromium-grade resilience, protocol racing, and stack optimizations ([57b3cc0](https://github.com/Lemon4ksan/aoni/commit/57b3cc00f6eff9e8b02fa64256e72b46ac8f5cd2))
* **network:** implement Chromium-grade resilience, protocol racing, and stack optimizations ([#4](https://github.com/Lemon4ksan/aoni/issues/4)) ([57b3cc0](https://github.com/Lemon4ksan/aoni/commit/57b3cc00f6eff9e8b02fa64256e72b46ac8f5cd2))
* **privacypass:** implement Privacy Pass and Private State Tokens (RFC 9576/9577) ([a7f20d2](https://github.com/Lemon4ksan/aoni/commit/a7f20d2be605de1a45a40278beb3b7f791b8992b))
* **probe:** implement L3/L4 network diagnostics, traceroute, PMTU discovery, GeoIP, and logger adapters ([#6](https://github.com/Lemon4ksan/aoni/issues/6)) ([f932c23](https://github.com/Lemon4ksan/aoni/commit/f932c23fa1e17a2e262709ded329e294be3e7df6))
* **realtime:** add draft-ietf-webtrans-http3-16 webtransport ([1591708](https://github.com/Lemon4ksan/aoni/commit/1591708216fd915a4e4a1bf6e85fea2a34337ec5))
* return deleted facade options ([a638a5b](https://github.com/Lemon4ksan/aoni/commit/a638a5b5c0596dc32398c844e0b11e84332fd30b))
* rewire fast client to perfectly integrate with new mach transport.Pool ([1177752](https://github.com/Lemon4ksan/aoni/commit/1177752ea873015a48f4be8c58030eae6ea26ea1))
* **security:** comprehensive security and stability hardening ([663b2da](https://github.com/Lemon4ksan/aoni/commit/663b2da5996435f5898f77c934b081be4cea724f))
* **simd:** accelerate quicvarint and h1 parsing ([2c64395](https://github.com/Lemon4ksan/aoni/commit/2c64395f4072119fd58604a1ba4529ba004f843e))
* support standard core.Request adapters in fast.Client ([855f737](https://github.com/Lemon4ksan/aoni/commit/855f73794d94b51b68fead0f0f40f2917bea70f1))
* **tunnel:** integrate enterprise SSH tunneling framework and dual inbound proxy server ([6be9e96](https://github.com/Lemon4ksan/aoni/commit/6be9e9639536233f82d1c676df975d3be4b7bc73))
* unify fast and aoni dial parity ([c908a88](https://github.com/Lemon4ksan/aoni/commit/c908a88d65bdb097eea292ee13e8d4a76318d97d))
* update documentation and unify generic naming ([2da6600](https://github.com/Lemon4ksan/aoni/commit/2da6600a2b93b93d0ac714d87444d08664a64cf3))
* **values:** prioritize query struct tag over url and json tags ([050a1f7](https://github.com/Lemon4ksan/aoni/commit/050a1f717140365bc822ddc93a80f2d7b7998f61))
* **vortex:** add top-level cover and bench command shortcuts ([e29ef3b](https://github.com/Lemon4ksan/aoni/commit/e29ef3bcdbc175db296bcf519e03537fa87eda8e))
* **webpush:** promote Sovereign WebPush into aoni core package ([c720070](https://github.com/Lemon4ksan/aoni/commit/c72007012fbc7f55b2050a823baaf5b43df4f240))
* **x,otel:** add aoni/grpc support ([af3773e](https://github.com/Lemon4ksan/aoni/commit/af3773e47467a8af24d27b96ae3239b3a395a1c6))
* **x/webpush:** implement Sovereign WebPush (RFC 8030, RFC 8291 ECE, RFC 8292 VAPID) ([af04ca7](https://github.com/Lemon4ksan/aoni/commit/af04ca724941c75c5ac102468400a9a715da080b))
* **x:** add native opentelemetry support ([84b5113](https://github.com/Lemon4ksan/aoni/commit/84b51139212021dfcf869c60ba414532599a337e))


### Bug Fixes

* cache timings on linux ([84b66cc](https://github.com/Lemon4ksan/aoni/commit/84b66cc1eae82437c3018d037e885b75afc37888))
* **ci:** fix linter issues, update wasm targets, and update fuzz script paths ([9cf0fc5](https://github.com/Lemon4ksan/aoni/commit/9cf0fc55fb51804bd51a7cfce6d1950566c99200))
* **ci:** fix linters, prune migrated packages from wasm build and fuzz suite ([998647d](https://github.com/Lemon4ksan/aoni/commit/998647d4d23f8c41e4a93cbbac4f63b18927ac10))
* **core:** compile errors in typed.go and client.go ([b0a27f6](https://github.com/Lemon4ksan/aoni/commit/b0a27f66c7b2d9d332effe09c9aad55245125d02))
* **core:** linter errors for renamed ResponseValidators and nolint ([59d7095](https://github.com/Lemon4ksan/aoni/commit/59d70951f19b400580a0313f8a8068e2fe829281))
* **decode:** reject truncated gRPC-Web frames and trailer payloads ([f826133](https://github.com/Lemon4ksan/aoni/commit/f826133fdae97c77718119ea634c1bffa5323536))
* **examples:** clean legacy module references and invalid ([d7693ad](https://github.com/Lemon4ksan/aoni/commit/d7693ad7a3772f68c00faec911b703e5ec0a17ef))
* **fast:** bound HTTP 421/408/425 auto-recovery recursion ([80eb709](https://github.com/Lemon4ksan/aoni/commit/80eb709e66f1df08557a691f6b06c426a56ff97f))
* **fast:** unify fast.Option with aoni.ClientOption and eliminate untyped opts ...any ([303e1bd](https://github.com/Lemon4ksan/aoni/commit/303e1bdb3a5d1294366383b525002fb8e357b1fc))
* format and tests ([a8f1b0b](https://github.com/Lemon4ksan/aoni/commit/a8f1b0b100c9907465f58c6f939f32baa49a6543))
* **grpc:** trailer status ([b9a524b](https://github.com/Lemon4ksan/aoni/commit/b9a524bb9d943856de25022f7e2f4053b900a92b))
* **h3engine:** close transport and UDP socket on connection removal ([5dcd49d](https://github.com/Lemon4ksan/aoni/commit/5dcd49dadae504a2c33b988c0c9f2e07a199f8a8))
* macos data reace and linter warning ([7226c83](https://github.com/Lemon4ksan/aoni/commit/7226c83f99e96b02a9b4ffd2b86be79c33b9150f))
* middleware and fast client parity ([e1f058a](https://github.com/Lemon4ksan/aoni/commit/e1f058a8ceda18ec8e4375ee95162dd1166407a6))
* **middleware:** prevent redundant reauth on concurrent expired sessions ([b864435](https://github.com/Lemon4ksan/aoni/commit/b864435f8ecb4759b9352c604ca1456feb9516cf))
* minor url and header inconveniences ([dc213ff](https://github.com/Lemon4ksan/aoni/commit/dc213ffc2583039936d006c0b7d40bfea10d33d0))
* **mod:** preserve RawPath when setting percent-escaped paths to prevent double-encoding ([5626675](https://github.com/Lemon4ksan/aoni/commit/5626675c40b5747942297487220c57fada09e130))
* **netdial:** reject extraneous data on HTTP CONNECT 200 OK ([ee06c23](https://github.com/Lemon4ksan/aoni/commit/ee06c23bcea42fead1323279818f6d67f9002595))
* random quic bug and update fasthttp ([ff81a6c](https://github.com/Lemon4ksan/aoni/commit/ff81a6c02a4ebc4b28c40eaa9bbbf118e9a386c5))
* resolve CI issues (gci/wsl formatting, mock race condition, leak check, and foundation v0.2.2 upgrade) ([282d5c0](https://github.com/Lemon4ksan/aoni/commit/282d5c002402a65a5c1d51aed00b6a8a882480d4))
* retries and GetBody ([ed6b7ae](https://github.com/Lemon4ksan/aoni/commit/ed6b7aebdd7cb8c25aaffde6cebfd46ab2fabd70))
* **security,resilience:** harden protocol edge cases and memory invariants ([31ce1f4](https://github.com/Lemon4ksan/aoni/commit/31ce1f4d6f3dbfd9d362e76438743ba6e642dc97))
* **security,resilience:** resolve 13 audit findings and refactor ([9df7109](https://github.com/Lemon4ksan/aoni/commit/9df71090e2c801617e557b8f00d6f27f5acb8b88))
* set GOEXPERIMENT="simd" ([af75080](https://github.com/Lemon4ksan/aoni/commit/af75080ce45c5d9461ea7dbe6d25db5e2ecb396e))
* skip mime and html check when using raw decoder ([c869eb8](https://github.com/Lemon4ksan/aoni/commit/c869eb858d73d11625e21324568bc1c413d9bfd2))
* **ssh,fast:** handle nil context gracefully without SIGSEGV ([ee27dfe](https://github.com/Lemon4ksan/aoni/commit/ee27dfe175bbcc22c08d2dc7a5364893fba06310))
* **std:** guard Response and Request against data races and double-free ([882933f](https://github.com/Lemon4ksan/aoni/commit/882933f741a048030406e8b887668075c33972ad))
* tests and extensions ([6050091](https://github.com/Lemon4ksan/aoni/commit/6050091d25a64120811539ae8ac7796be35120cc))
* **tests:** update deprecated varint import to foundation ([8ae359e](https://github.com/Lemon4ksan/aoni/commit/8ae359eded1be0e09b10f9450fd9fdd66e95b8a5))
* throw error on incorrect ws upgrade ([ce346c3](https://github.com/Lemon4ksan/aoni/commit/ce346c3b80b79dc624d7304a52234a87909c8700))
* **transport:** support uTLS and custom TLS wrappers for ALPN protocol negotiation ([89b8c81](https://github.com/Lemon4ksan/aoni/commit/89b8c8108d2bc4950c70783811f0fde0597d2d7a))
* **tunnel/masque:** properly frame HTTP Datagrams over QUIC and Capsules per RFC 9297, 9298, 9484 ([ec7064e](https://github.com/Lemon4ksan/aoni/commit/ec7064e69d5f962314fa4b299cd9a739d96edec0))
* update ast and bin imports to new foundation namespaces ([927e66d](https://github.com/Lemon4ksan/aoni/commit/927e66d30a4530a79f9fc005689c32c5f17a15ae))
* urls and json ([5874ec0](https://github.com/Lemon4ksan/aoni/commit/5874ec0d6fb91a833470d71d744b205793cb900b))


### Performance Improvements

* **cookie:** resolve memory leaks and disk I/O spam in Jar ([97a1444](https://github.com/Lemon4ksan/aoni/commit/97a144434da501f606bb17ee22b4c0b9352f3514))
* **fast:** zero-alloc recycling, h2 singleflight dials, and multiprotocol benchmarks ([b0602b0](https://github.com/Lemon4ksan/aoni/commit/b0602b0742c3bee3ce6d30f6ee7a8e7a13bc4edb))
