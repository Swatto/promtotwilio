# Changelog

## [1.10.12](https://github.com/Swatto/promtotwilio/compare/v1.10.11...v1.10.12) (2026-12-27)


### Bug fixes

* respect per-alert status in Alertmanager batches ([#89](https://github.com/Swatto/promtotwilio/issues/89)) ([2cc1060](https://github.com/Swatto/promtotwilio/commit/2cc1060164a66f40a9b18e3b112744586d657fa1))

## [1.10.11](https://github.com/Swatto/promtotwilio/compare/v1.10.10...v1.10.11) (2026-12-23)


### Performance

* format alerts without regexp and decode only the fields we use ([#84](https://github.com/Swatto/promtotwilio/issues/84)) ([79e8202](https://github.com/Swatto/promtotwilio/commit/79e8202cf670d5eb4610afa9cdb366e93e94dcc7))


### Dependencies

* **docker:** refresh base image digests ([#86](https://github.com/Swatto/promtotwilio/issues/86)) ([d68ebcf](https://github.com/Swatto/promtotwilio/commit/d68ebcf8e9b57a6afd516d43e1e9fe51d1e90117))
* **docker:** refresh golang builder digest ([#87](https://github.com/Swatto/promtotwilio/issues/87)) ([4588c57](https://github.com/Swatto/promtotwilio/commit/4588c57521abd25edf7c6a9fa7431120623a618d))

## [1.10.10](https://github.com/Swatto/promtotwilio/compare/v1.10.9...v1.10.10) (2026-12-15)


### Dependencies

* **docker:** update Go to 1.27.5 for stdlib security fixes ([#80](https://github.com/Swatto/promtotwilio/issues/80)) ([a7eb67e](https://github.com/Swatto/promtotwilio/commit/a7eb67ec5ee48564cd59e847bf21f95543caffc5))

## [1.10.9](https://github.com/Swatto/promtotwilio/compare/v1.10.8...v1.10.9) (2026-12-01)


### Dependencies

* **docker:** bump golang from `0a5f7fe` to `70bd7dd` ([#73](https://github.com/Swatto/promtotwilio/issues/73)) ([a2c053f](https://github.com/Swatto/promtotwilio/commit/a2c053f175b75d1d480f0b3cabf86f6d82926b47))

## [1.10.8](https://github.com/Swatto/promtotwilio/compare/v1.10.7...v1.10.8) (2026-11-14)


### Dependencies

* **docker:** update Go to 1.27.4 for stdlib security fix ([#66](https://github.com/Swatto/promtotwilio/issues/66)) ([5fec255](https://github.com/Swatto/promtotwilio/commit/5fec2550ef3092902c5a980b9b004a85cf85f8cd))

## [1.10.7](https://github.com/Swatto/promtotwilio/compare/v1.10.6...v1.10.7) (2026-11-03)


### Bug fixes

* **ci:** stop e2e failures from passing CI and remove timing flakes ([#62](https://github.com/Swatto/promtotwilio/issues/62)) ([d8f6735](https://github.com/Swatto/promtotwilio/commit/d8f6735d61ea3a578b89a548dad4dac81a2f3a54))
* correct label substitution and UTF-8 truncation; simplify handler ([5261cf8](https://github.com/Swatto/promtotwilio/commit/5261cf895e64763738d22234c7202bf54786a543))
* correct label substitution and UTF-8 truncation; simplify handler ([cae9ef0](https://github.com/Swatto/promtotwilio/commit/cae9ef0ce7b729e30ef572ffc3cac1f809679e2d))
* fail at startup on invalid RATE_LIMIT or MAX_MESSAGE_LENGTH instead of silently ignoring them ([#61](https://github.com/Swatto/promtotwilio/issues/61)) ([4e0b32b](https://github.com/Swatto/promtotwilio/commit/4e0b32be6d116a14d4d4b648aee06d288ac3618e))
* stop duplicate and unbounded SMS sends to Twilio ([#63](https://github.com/Swatto/promtotwilio/issues/63)) ([e77aeb3](https://github.com/Swatto/promtotwilio/commit/e77aeb3e471f1efc39beff5b9c77db2cbcf828af))

## [1.10.6](https://github.com/Swatto/promtotwilio/compare/v1.10.5...v1.10.6) (2026-10-26)


### Documentation

* add a security policy ([da28491](https://github.com/Swatto/promtotwilio/commit/da284910a9a97a169d55d874bb5093e3dd688a59))
* add a security policy ([cfa22d7](https://github.com/Swatto/promtotwilio/commit/cfa22d7fe3312fbd5cae3cf4d65d5618cebcac8c))

## [1.10.5](https://github.com/Swatto/promtotwilio/compare/v1.10.4...v1.10.5) (2026-10-24)


### Bug fixes

* **test:** close idle client connections before stopping the server ([d089ed0](https://github.com/Swatto/promtotwilio/commit/d089ed0b2e0aa3939d94b9838edba0fdf4c1f8b8))
