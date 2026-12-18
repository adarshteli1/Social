# Changelog

## [1.5.2](https://github.com/adarshteli1/Social/compare/v1.5.1...v1.5.2) (2026-12-18)


### Bug Fixes

* correct follower relationships in user feed query ([7ec50e5](https://github.com/adarshteli1/Social/commit/7ec50e559d1c90bb693f3692766e1949bc4a91bc))

## [1.5.1](https://github.com/adarshteli1/Social/compare/v1.5.0...v1.5.1) (2026-12-16)


### Bug Fixes

* improve social API reliability and error handling ([c1cf0ff](https://github.com/adarshteli1/Social/commit/c1cf0ffa02a44bc404b210c6bd8abb22439452eb))

## [1.5.0](https://github.com/adarshteli1/Social/compare/v1.4.0...v1.5.0) (2026-12-15)


### Features

* add automation workflow ([fffe6ac](https://github.com/adarshteli1/Social/commit/fffe6acad3892c4b402beae9b87a709a250b17df))
* add automation workflow ([0967da0](https://github.com/adarshteli1/Social/commit/0967da06c6afcaf705ccd57d7af3783bc88e6405))
* add automation workflow ([ac02c4b](https://github.com/adarshteli1/Social/commit/ac02c4bafb808232e489be9e9bb1f8f415a6d96e))
* Add Docker and AWS build files ([5349b15](https://github.com/adarshteli1/Social/commit/5349b15da06d829614ea968dc56cee10c4e0b754))
* add update-version workflow ([d0a187f](https://github.com/adarshteli1/Social/commit/d0a187fa7f6573a7d87bb40fbcd9a7e112176b68))
* **api:** add fixed-window IP rate limiter middleware ([cb65839](https://github.com/adarshteli1/Social/commit/cb658397713924219d74c1366c0fb0bbcdc54f6b))
* **api:** add graceful shutdown with signal handling ([a0d08cd](https://github.com/adarshteli1/Social/commit/a0d08cd2b5840f88e6ae698dc8e5a83863c80bca))
* **api:** add graceful shutdown with signal handling ([eaa559c](https://github.com/adarshteli1/Social/commit/eaa559ccf2f63fe3c57a786a2ad3835b26a26701))
* **api:** add jsonResponse envelope wrapper for consistent API payloads ([5117b89](https://github.com/adarshteli1/Social/commit/5117b8933d56eab0db9ff167a88d1022d69bcd25))
* **api:** configure CORS origin and update user activation response ([45ad20a](https://github.com/adarshteli1/Social/commit/45ad20a05cf1dba73b2317ff4e3604fe3fccb9c5))
* **api:** implement fixed-window rate limiter and middleware integration tests ([3a8713a](https://github.com/adarshteli1/Social/commit/3a8713a54fe3e94b12f99dcca06a3c95d08be36b))
* **api:** implement fixed-window rate limiter and middleware integration tests ([c462877](https://github.com/adarshteli1/Social/commit/c462877cb0094a3413b4b51419372052c428ed84))
* **auth:** add JWT token middleware and token generation handler ([67d7d86](https://github.com/adarshteli1/Social/commit/67d7d86a9d5840b68f1f52bfe981c5b1152066c1))
* **auth:** add roles migrations, ownership checks, and fix comment join query ([0e87ee3](https://github.com/adarshteli1/Social/commit/0e87ee3c8ff260a1e4fc8b32004b01d1f48b6a25))
* **auth:** implement Basic Auth middleware and JWT token generation ([56b4a0c](https://github.com/adarshteli1/Social/commit/56b4a0c8779eddd80ed4167a4bf1ff6ec9173e03))
* **auth:** implement user registration and token activation endpoints ([3f98eda](https://github.com/adarshteli1/Social/commit/3f98eda0c9059f898d706351e83c62b321dec616))
* **auth:** implement user registration handler and transactional invitation store ([fa8848e](https://github.com/adarshteli1/Social/commit/fa8848e8360cac136da37b2f2c44100c84e66d79))
* **auth:** implement user registration handler and transactional invitation store ([0515f90](https://github.com/adarshteli1/Social/commit/0515f900ba83b7bba31c8a5eaffebde0201a32ea))
* **cache:** add Redis client and user cache storage layer ([76ae56c](https://github.com/adarshteli1/Social/commit/76ae56c7c4ce3d42d322617c362ca5241dc10f88))
* **comments:** add createCommentHandler with validation and 201 Created response ([8463c4c](https://github.com/adarshteli1/Social/commit/8463c4c0921663536a6c0cd1a2a6a6f7c632bf9a))
* **feed:** add pagination and sorting support for user feed ([15ce280](https://github.com/adarshteli1/Social/commit/15ce280b45624f47cb19fbf78a66691f52b9b0f3))
* **feed:** add search, tag filtering, and time range pagination to user feed ([4d6bf41](https://github.com/adarshteli1/Social/commit/4d6bf41737235b13f6c3d4a2fa9d92640b5c560d))
* **feed:** add user feed store query, handler, and route ([22d5a0d](https://github.com/adarshteli1/Social/commit/22d5a0db07bbd22616a943754258a2d009291cfa))
* **followers:** add follow/unfollow handlers, store methods, and search/fk indexes ([83c3152](https://github.com/adarshteli1/Social/commit/83c3152955bbc4af123f03bf0a4fa758dffb5732))
* **mailer:** integrate Resend email delivery and user invitation template ([00f3308](https://github.com/adarshteli1/Social/commit/00f33081f4b30462fee6cd1b01bfe21fed3941bf))
* **mailer:** integrate Resend for production and Mailtrap sandbox for testing ([3c0b71d](https://github.com/adarshteli1/Social/commit/3c0b71dcb73e16a78f3596d0fbe63c71350c05a5))
* **posts:** add delete post endpoint and store method ([ab3cf5e](https://github.com/adarshteli1/Social/commit/ab3cf5e26988cfd738caf9b7a3c42e49073f4c97))
* **posts:** add optimistic concurrency control with 409 Conflict handling ([5eacbbd](https://github.com/adarshteli1/Social/commit/5eacbbd6f0ae675f3e5cd9c0af4e0708f0e75d2d))
* **posts:** Adding Errors ([20c7065](https://github.com/adarshteli1/Social/commit/20c70650b29e16197f197340a73b9348a76ce274))
* **posts:** complete post handlers and context middleware flow ([764a630](https://github.com/adarshteli1/Social/commit/764a630a118ca313eaebc7a7d0916f689f2b1b6e))
* **posts:** created and validated post creation endpoint and storage ([714c318](https://github.com/adarshteli1/Social/commit/714c3185eb12c5163eefa1fa9ef4256683e4ca67))
* **posts:** Creating PostHandler ([3b927e0](https://github.com/adarshteli1/Social/commit/3b927e00d607b31866adbd2179da3b9db4954022))
* **posts:** Extracting Post From PostId ([83b53d3](https://github.com/adarshteli1/Social/commit/83b53d3a3fd0979948dd8dee5405267e95ca184e))
* **posts:** Extracting Post From PostId ([1047898](https://github.com/adarshteli1/Social/commit/104789862930fa04de856d8005f44e47f79b6328))
* **posts:** Extracting Post From PostId ([ad71193](https://github.com/adarshteli1/Social/commit/ad711931623ce4a8596563726a1312fef4b6eb3a))
* **posts:** implement Update method with optimistic version locking ([a32f4c7](https://github.com/adarshteli1/Social/commit/a32f4c7c1dc4cafe30bbe0e6bf65287fa5507bbc))
* **posts:** implement Update method with optimistic version locking ([cbc94d3](https://github.com/adarshteli1/Social/commit/cbc94d3c26cb8f1d9c951fb98bfad13ee8abe13d))
* **posts:** Testing Comments on Post ([e354077](https://github.com/adarshteli1/Social/commit/e3540773f53cc56f7db122a3883addef23af36a2))
* **README:** Added the Readme.md ([d47d650](https://github.com/adarshteli1/Social/commit/d47d650e6721498acde587984e8be6858280beea))
* **README:** Added the Readme.md ([d815df1](https://github.com/adarshteli1/Social/commit/d815df1c6de5c7174170a5167801ccb5483490e3))
* release please script ([8adae37](https://github.com/adarshteli1/Social/commit/8adae3729d296a8f5a4b16a0506b3606c7277d0d))
* Updating MakeFile ([f9bbb2f](https://github.com/adarshteli1/Social/commit/f9bbb2fe15bc9949513379016b5ca7c399362697))
* **users:** add GetUserById store method and getUserHandler with 404 handling ([98995be](https://github.com/adarshteli1/Social/commit/98995be0722795f80eacf437829ef10db3e6ba8b))
* **web:** add React account confirmation flow and UI ([a344595](https://github.com/adarshteli1/Social/commit/a344595b4251d088ad17a3067fffd2665a95632e))
* **web:** scaffold Vite React frontend with CORS and account activation page ([6fb73bc](https://github.com/adarshteli1/Social/commit/6fb73bc1f9b714a3b4604a7195be45e2769a1f06))
* **web:** scaffold Vite React frontend with CORS and account activation page ([f125c9c](https://github.com/adarshteli1/Social/commit/f125c9c95b0a8ad02ab820b81333c1482654a8d8))


### Bug Fixes

* harden auth, rate limiter, followers store, db migrations, and update README ([2b554a4](https://github.com/adarshteli1/Social/commit/2b554a44f3ca893dc1310a44b19d5b36c6a8c5c9))
* **ratelimiter:** use exclusive Lock instead of RLock when mutating clients map ([387b18f](https://github.com/adarshteli1/Social/commit/387b18f352414857eb98bc081fb648ae475fc59b))
* **README:** Updating the Readme ([d3c086c](https://github.com/adarshteli1/Social/commit/d3c086cf9ac0d76c3a509e94d5016ae3e2a48a30))
* **README:** Updating the Readme ([826c8e3](https://github.com/adarshteli1/Social/commit/826c8e3e9d1b8b552c08f73466b7d37ec2ffa644))
* remove deprecated RealIP middleware and lowercase store error strings ([73bf42a](https://github.com/adarshteli1/Social/commit/73bf42af91afe77d0b73eb3e659740b7ebaa76a7))
* token validation ([602e5ff](https://github.com/adarshteli1/Social/commit/602e5ff4d3021d7a168e8c80f5a2dcce4e1b58db))

## [1.4.0](https://github.com/adarshteli1/Social/compare/v1.3.0...v1.4.0) (2026-12-15)


### Features

* add automation workflow ([fffe6ac](https://github.com/adarshteli1/Social/commit/fffe6acad3892c4b402beae9b87a709a250b17df))
* add automation workflow ([0967da0](https://github.com/adarshteli1/Social/commit/0967da06c6afcaf705ccd57d7af3783bc88e6405))
* add automation workflow ([ac02c4b](https://github.com/adarshteli1/Social/commit/ac02c4bafb808232e489be9e9bb1f8f415a6d96e))
* Add Docker and AWS build files ([5349b15](https://github.com/adarshteli1/Social/commit/5349b15da06d829614ea968dc56cee10c4e0b754))
* add update-version workflow ([d0a187f](https://github.com/adarshteli1/Social/commit/d0a187fa7f6573a7d87bb40fbcd9a7e112176b68))
* **api:** add fixed-window IP rate limiter middleware ([cb65839](https://github.com/adarshteli1/Social/commit/cb658397713924219d74c1366c0fb0bbcdc54f6b))
* **api:** add graceful shutdown with signal handling ([a0d08cd](https://github.com/adarshteli1/Social/commit/a0d08cd2b5840f88e6ae698dc8e5a83863c80bca))
* **api:** add graceful shutdown with signal handling ([eaa559c](https://github.com/adarshteli1/Social/commit/eaa559ccf2f63fe3c57a786a2ad3835b26a26701))
* **api:** add jsonResponse envelope wrapper for consistent API payloads ([5117b89](https://github.com/adarshteli1/Social/commit/5117b8933d56eab0db9ff167a88d1022d69bcd25))
* **api:** configure CORS origin and update user activation response ([45ad20a](https://github.com/adarshteli1/Social/commit/45ad20a05cf1dba73b2317ff4e3604fe3fccb9c5))
* **api:** implement fixed-window rate limiter and middleware integration tests ([3a8713a](https://github.com/adarshteli1/Social/commit/3a8713a54fe3e94b12f99dcca06a3c95d08be36b))
* **api:** implement fixed-window rate limiter and middleware integration tests ([c462877](https://github.com/adarshteli1/Social/commit/c462877cb0094a3413b4b51419372052c428ed84))
* **auth:** add JWT token middleware and token generation handler ([67d7d86](https://github.com/adarshteli1/Social/commit/67d7d86a9d5840b68f1f52bfe981c5b1152066c1))
* **auth:** add roles migrations, ownership checks, and fix comment join query ([0e87ee3](https://github.com/adarshteli1/Social/commit/0e87ee3c8ff260a1e4fc8b32004b01d1f48b6a25))
* **auth:** implement Basic Auth middleware and JWT token generation ([56b4a0c](https://github.com/adarshteli1/Social/commit/56b4a0c8779eddd80ed4167a4bf1ff6ec9173e03))
* **auth:** implement user registration and token activation endpoints ([3f98eda](https://github.com/adarshteli1/Social/commit/3f98eda0c9059f898d706351e83c62b321dec616))
* **auth:** implement user registration handler and transactional invitation store ([fa8848e](https://github.com/adarshteli1/Social/commit/fa8848e8360cac136da37b2f2c44100c84e66d79))
* **auth:** implement user registration handler and transactional invitation store ([0515f90](https://github.com/adarshteli1/Social/commit/0515f900ba83b7bba31c8a5eaffebde0201a32ea))
* **cache:** add Redis client and user cache storage layer ([76ae56c](https://github.com/adarshteli1/Social/commit/76ae56c7c4ce3d42d322617c362ca5241dc10f88))
* **comments:** add createCommentHandler with validation and 201 Created response ([8463c4c](https://github.com/adarshteli1/Social/commit/8463c4c0921663536a6c0cd1a2a6a6f7c632bf9a))
* **feed:** add pagination and sorting support for user feed ([15ce280](https://github.com/adarshteli1/Social/commit/15ce280b45624f47cb19fbf78a66691f52b9b0f3))
* **feed:** add search, tag filtering, and time range pagination to user feed ([4d6bf41](https://github.com/adarshteli1/Social/commit/4d6bf41737235b13f6c3d4a2fa9d92640b5c560d))
* **feed:** add user feed store query, handler, and route ([22d5a0d](https://github.com/adarshteli1/Social/commit/22d5a0db07bbd22616a943754258a2d009291cfa))
* **followers:** add follow/unfollow handlers, store methods, and search/fk indexes ([83c3152](https://github.com/adarshteli1/Social/commit/83c3152955bbc4af123f03bf0a4fa758dffb5732))
* **mailer:** integrate Resend email delivery and user invitation template ([00f3308](https://github.com/adarshteli1/Social/commit/00f33081f4b30462fee6cd1b01bfe21fed3941bf))
* **mailer:** integrate Resend for production and Mailtrap sandbox for testing ([3c0b71d](https://github.com/adarshteli1/Social/commit/3c0b71dcb73e16a78f3596d0fbe63c71350c05a5))
* **posts:** add delete post endpoint and store method ([ab3cf5e](https://github.com/adarshteli1/Social/commit/ab3cf5e26988cfd738caf9b7a3c42e49073f4c97))
* **posts:** add optimistic concurrency control with 409 Conflict handling ([5eacbbd](https://github.com/adarshteli1/Social/commit/5eacbbd6f0ae675f3e5cd9c0af4e0708f0e75d2d))
* **posts:** Adding Errors ([20c7065](https://github.com/adarshteli1/Social/commit/20c70650b29e16197f197340a73b9348a76ce274))
* **posts:** complete post handlers and context middleware flow ([764a630](https://github.com/adarshteli1/Social/commit/764a630a118ca313eaebc7a7d0916f689f2b1b6e))
* **posts:** created and validated post creation endpoint and storage ([714c318](https://github.com/adarshteli1/Social/commit/714c3185eb12c5163eefa1fa9ef4256683e4ca67))
* **posts:** Creating PostHandler ([3b927e0](https://github.com/adarshteli1/Social/commit/3b927e00d607b31866adbd2179da3b9db4954022))
* **posts:** Extracting Post From PostId ([83b53d3](https://github.com/adarshteli1/Social/commit/83b53d3a3fd0979948dd8dee5405267e95ca184e))
* **posts:** Extracting Post From PostId ([1047898](https://github.com/adarshteli1/Social/commit/104789862930fa04de856d8005f44e47f79b6328))
* **posts:** Extracting Post From PostId ([ad71193](https://github.com/adarshteli1/Social/commit/ad711931623ce4a8596563726a1312fef4b6eb3a))
* **posts:** implement Update method with optimistic version locking ([a32f4c7](https://github.com/adarshteli1/Social/commit/a32f4c7c1dc4cafe30bbe0e6bf65287fa5507bbc))
* **posts:** implement Update method with optimistic version locking ([cbc94d3](https://github.com/adarshteli1/Social/commit/cbc94d3c26cb8f1d9c951fb98bfad13ee8abe13d))
* **posts:** Testing Comments on Post ([e354077](https://github.com/adarshteli1/Social/commit/e3540773f53cc56f7db122a3883addef23af36a2))
* **README:** Added the Readme.md ([d47d650](https://github.com/adarshteli1/Social/commit/d47d650e6721498acde587984e8be6858280beea))
* **README:** Added the Readme.md ([d815df1](https://github.com/adarshteli1/Social/commit/d815df1c6de5c7174170a5167801ccb5483490e3))
* release please script ([8adae37](https://github.com/adarshteli1/Social/commit/8adae3729d296a8f5a4b16a0506b3606c7277d0d))
* Updating MakeFile ([f9bbb2f](https://github.com/adarshteli1/Social/commit/f9bbb2fe15bc9949513379016b5ca7c399362697))
* **users:** add GetUserById store method and getUserHandler with 404 handling ([98995be](https://github.com/adarshteli1/Social/commit/98995be0722795f80eacf437829ef10db3e6ba8b))
* **web:** add React account confirmation flow and UI ([a344595](https://github.com/adarshteli1/Social/commit/a344595b4251d088ad17a3067fffd2665a95632e))
* **web:** scaffold Vite React frontend with CORS and account activation page ([6fb73bc](https://github.com/adarshteli1/Social/commit/6fb73bc1f9b714a3b4604a7195be45e2769a1f06))
* **web:** scaffold Vite React frontend with CORS and account activation page ([f125c9c](https://github.com/adarshteli1/Social/commit/f125c9c95b0a8ad02ab820b81333c1482654a8d8))


### Bug Fixes

* harden auth, rate limiter, followers store, db migrations, and update README ([2b554a4](https://github.com/adarshteli1/Social/commit/2b554a44f3ca893dc1310a44b19d5b36c6a8c5c9))
* **ratelimiter:** use exclusive Lock instead of RLock when mutating clients map ([387b18f](https://github.com/adarshteli1/Social/commit/387b18f352414857eb98bc081fb648ae475fc59b))
* **README:** Updating the Readme ([826c8e3](https://github.com/adarshteli1/Social/commit/826c8e3e9d1b8b552c08f73466b7d37ec2ffa644))
* remove deprecated RealIP middleware and lowercase store error strings ([73bf42a](https://github.com/adarshteli1/Social/commit/73bf42af91afe77d0b73eb3e659740b7ebaa76a7))
* token validation ([602e5ff](https://github.com/adarshteli1/Social/commit/602e5ff4d3021d7a168e8c80f5a2dcce4e1b58db))

## [1.3.0](https://github.com/adarshteli1/Social/compare/v1.2.0...v1.3.0) (2026-12-15)


### Features

* Updating MakeFile ([f9bbb2f](https://github.com/adarshteli1/Social/commit/f9bbb2fe15bc9949513379016b5ca7c399362697))

## [1.2.0](https://github.com/adarshteli1/Social/compare/v1.1.0...v1.2.0) (2026-12-14)


### Features

* Add Docker and AWS build files ([5349b15](https://github.com/adarshteli1/Social/commit/5349b15da06d829614ea968dc56cee10c4e0b754))

## [1.1.0](https://github.com/adarshteli1/Social/compare/v1.0.0...v1.1.0) (2026-12-13)


### Features

* add update-version workflow ([d0a187f](https://github.com/adarshteli1/Social/commit/d0a187fa7f6573a7d87bb40fbcd9a7e112176b68))

## 1.0.0 (2026-12-13)


### Features

* add automation workflow ([fffe6ac](https://github.com/adarshteli1/Social/commit/fffe6acad3892c4b402beae9b87a709a250b17df))
* add automation workflow ([0967da0](https://github.com/adarshteli1/Social/commit/0967da06c6afcaf705ccd57d7af3783bc88e6405))
* add automation workflow ([ac02c4b](https://github.com/adarshteli1/Social/commit/ac02c4bafb808232e489be9e9bb1f8f415a6d96e))
* **api:** add fixed-window IP rate limiter middleware ([cb65839](https://github.com/adarshteli1/Social/commit/cb658397713924219d74c1366c0fb0bbcdc54f6b))
* **api:** add graceful shutdown with signal handling ([a0d08cd](https://github.com/adarshteli1/Social/commit/a0d08cd2b5840f88e6ae698dc8e5a83863c80bca))
* **api:** add graceful shutdown with signal handling ([eaa559c](https://github.com/adarshteli1/Social/commit/eaa559ccf2f63fe3c57a786a2ad3835b26a26701))
* **api:** add jsonResponse envelope wrapper for consistent API payloads ([5117b89](https://github.com/adarshteli1/Social/commit/5117b8933d56eab0db9ff167a88d1022d69bcd25))
* **api:** configure CORS origin and update user activation response ([45ad20a](https://github.com/adarshteli1/Social/commit/45ad20a05cf1dba73b2317ff4e3604fe3fccb9c5))
* **api:** implement fixed-window rate limiter and middleware integration tests ([3a8713a](https://github.com/adarshteli1/Social/commit/3a8713a54fe3e94b12f99dcca06a3c95d08be36b))
* **api:** implement fixed-window rate limiter and middleware integration tests ([c462877](https://github.com/adarshteli1/Social/commit/c462877cb0094a3413b4b51419372052c428ed84))
* **auth:** add JWT token middleware and token generation handler ([67d7d86](https://github.com/adarshteli1/Social/commit/67d7d86a9d5840b68f1f52bfe981c5b1152066c1))
* **auth:** add roles migrations, ownership checks, and fix comment join query ([0e87ee3](https://github.com/adarshteli1/Social/commit/0e87ee3c8ff260a1e4fc8b32004b01d1f48b6a25))
* **auth:** implement Basic Auth middleware and JWT token generation ([56b4a0c](https://github.com/adarshteli1/Social/commit/56b4a0c8779eddd80ed4167a4bf1ff6ec9173e03))
* **auth:** implement user registration and token activation endpoints ([3f98eda](https://github.com/adarshteli1/Social/commit/3f98eda0c9059f898d706351e83c62b321dec616))
* **auth:** implement user registration handler and transactional invitation store ([fa8848e](https://github.com/adarshteli1/Social/commit/fa8848e8360cac136da37b2f2c44100c84e66d79))
* **auth:** implement user registration handler and transactional invitation store ([0515f90](https://github.com/adarshteli1/Social/commit/0515f900ba83b7bba31c8a5eaffebde0201a32ea))
* **cache:** add Redis client and user cache storage layer ([76ae56c](https://github.com/adarshteli1/Social/commit/76ae56c7c4ce3d42d322617c362ca5241dc10f88))
* **comments:** add createCommentHandler with validation and 201 Created response ([8463c4c](https://github.com/adarshteli1/Social/commit/8463c4c0921663536a6c0cd1a2a6a6f7c632bf9a))
* **feed:** add pagination and sorting support for user feed ([15ce280](https://github.com/adarshteli1/Social/commit/15ce280b45624f47cb19fbf78a66691f52b9b0f3))
* **feed:** add search, tag filtering, and time range pagination to user feed ([4d6bf41](https://github.com/adarshteli1/Social/commit/4d6bf41737235b13f6c3d4a2fa9d92640b5c560d))
* **feed:** add user feed store query, handler, and route ([22d5a0d](https://github.com/adarshteli1/Social/commit/22d5a0db07bbd22616a943754258a2d009291cfa))
* **followers:** add follow/unfollow handlers, store methods, and search/fk indexes ([83c3152](https://github.com/adarshteli1/Social/commit/83c3152955bbc4af123f03bf0a4fa758dffb5732))
* **mailer:** integrate Resend email delivery and user invitation template ([00f3308](https://github.com/adarshteli1/Social/commit/00f33081f4b30462fee6cd1b01bfe21fed3941bf))
* **mailer:** integrate Resend for production and Mailtrap sandbox for testing ([3c0b71d](https://github.com/adarshteli1/Social/commit/3c0b71dcb73e16a78f3596d0fbe63c71350c05a5))
* **posts:** add delete post endpoint and store method ([ab3cf5e](https://github.com/adarshteli1/Social/commit/ab3cf5e26988cfd738caf9b7a3c42e49073f4c97))
* **posts:** add optimistic concurrency control with 409 Conflict handling ([5eacbbd](https://github.com/adarshteli1/Social/commit/5eacbbd6f0ae675f3e5cd9c0af4e0708f0e75d2d))
* **posts:** Adding Errors ([20c7065](https://github.com/adarshteli1/Social/commit/20c70650b29e16197f197340a73b9348a76ce274))
* **posts:** complete post handlers and context middleware flow ([764a630](https://github.com/adarshteli1/Social/commit/764a630a118ca313eaebc7a7d0916f689f2b1b6e))
* **posts:** created and validated post creation endpoint and storage ([714c318](https://github.com/adarshteli1/Social/commit/714c3185eb12c5163eefa1fa9ef4256683e4ca67))
* **posts:** Creating PostHandler ([3b927e0](https://github.com/adarshteli1/Social/commit/3b927e00d607b31866adbd2179da3b9db4954022))
* **posts:** Extracting Post From PostId ([83b53d3](https://github.com/adarshteli1/Social/commit/83b53d3a3fd0979948dd8dee5405267e95ca184e))
* **posts:** Extracting Post From PostId ([1047898](https://github.com/adarshteli1/Social/commit/104789862930fa04de856d8005f44e47f79b6328))
* **posts:** Extracting Post From PostId ([ad71193](https://github.com/adarshteli1/Social/commit/ad711931623ce4a8596563726a1312fef4b6eb3a))
* **posts:** implement Update method with optimistic version locking ([a32f4c7](https://github.com/adarshteli1/Social/commit/a32f4c7c1dc4cafe30bbe0e6bf65287fa5507bbc))
* **posts:** implement Update method with optimistic version locking ([cbc94d3](https://github.com/adarshteli1/Social/commit/cbc94d3c26cb8f1d9c951fb98bfad13ee8abe13d))
* **posts:** Testing Comments on Post ([e354077](https://github.com/adarshteli1/Social/commit/e3540773f53cc56f7db122a3883addef23af36a2))
* **README:** Added the Readme.md ([d47d650](https://github.com/adarshteli1/Social/commit/d47d650e6721498acde587984e8be6858280beea))
* **README:** Added the Readme.md ([d815df1](https://github.com/adarshteli1/Social/commit/d815df1c6de5c7174170a5167801ccb5483490e3))
* release please script ([8adae37](https://github.com/adarshteli1/Social/commit/8adae3729d296a8f5a4b16a0506b3606c7277d0d))
* **users:** add GetUserById store method and getUserHandler with 404 handling ([98995be](https://github.com/adarshteli1/Social/commit/98995be0722795f80eacf437829ef10db3e6ba8b))
* **web:** add React account confirmation flow and UI ([a344595](https://github.com/adarshteli1/Social/commit/a344595b4251d088ad17a3067fffd2665a95632e))
* **web:** scaffold Vite React frontend with CORS and account activation page ([6fb73bc](https://github.com/adarshteli1/Social/commit/6fb73bc1f9b714a3b4604a7195be45e2769a1f06))
* **web:** scaffold Vite React frontend with CORS and account activation page ([f125c9c](https://github.com/adarshteli1/Social/commit/f125c9c95b0a8ad02ab820b81333c1482654a8d8))


### Bug Fixes

* remove deprecated RealIP middleware and lowercase store error strings ([73bf42a](https://github.com/adarshteli1/Social/commit/73bf42af91afe77d0b73eb3e659740b7ebaa76a7))
* token validation ([602e5ff](https://github.com/adarshteli1/Social/commit/602e5ff4d3021d7a168e8c80f5a2dcce4e1b58db))
