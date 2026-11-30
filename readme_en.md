# Random API Go

[简体中文](readme.md) | English

Random API Go is a self-hosted random image/video API service written in Go, with multiple data sources and an admin panel. It is built for blogs, forums, galleries, video sites, and small communities.

![image](data/ScreenShot_2026-05-31_061426_579.png)

## Why this project matters

Random API Go serves small websites, blogs, forums, image/video collections, and community projects. It supports multiple data sources including LskyPro, S3-compatible object storage, manual configuration, and generic GET/POST APIs. The project is actively maintained and provides a lightweight alternative for users who want to avoid relying on closed or unstable third-party random image/video APIs.

## Features

- 🎯 Multiple data sources: LskyPro API, S3-compatible object storage, manual configuration, generic APIs (GET/POST)
- 🔐 OAuth 2.0 admin login (CZL Connect)
- 💾 SQLite storage
- ⚡ In-memory caching; list-based sources (LskyPro / S3 / manual) are synced periodically in the background
- 📊 Live sync progress in the admin panel (album, page, URLs collected, rate-limit retry countdown)
- 🔄 URL replacement rules
- 📝 Configurable homepage content
- 🎨 Modern web admin interface

## Deployment and discussion

<https://www.sunai.net/t/topic/127> (Chinese)

## Maintenance roadmap

- Improve test coverage for data source adapters
- Add automated checks for API compatibility
- Improve Docker deployment and upgrade workflows
- Add security review for OAuth, admin panel, and storage configuration
- Use AI-assisted PR review and release note generation

## License

MIT License
