# Missing and Future Features

The [first self-hosted preview](https://github.com/ntrp/project-mema/milestone/1)
sets the release scope. [Current features](current-features.md) includes the
preview work in this checkout, pending publication. The remaining product
work below excludes the automated dependency dashboard.

## Product backlog

### Operations

- [ ] **Backup UI and jobs** — the preview ships a [command-line recovery
      workflow](../recovery.md). Admin API, creation, download, upload, preview
      and restore screens remain follow-up work under
      [#45](https://github.com/ntrp/project-mema/issues/45).
- [ ] **Decide the advanced operations surface** — scope V0/V1 versus deferred
      capabilities and produce ADRs/follow-up issues
      ([#49](https://github.com/ntrp/project-mema/issues/49)).
  - [ ] API keys for automation, if accepted.
  - [ ] Webhook event types and delivery guarantees, if accepted.
  - [ ] Authenticated metrics and label policy, if accepted.
  - [ ] Reverse-proxy authentication boundaries, if accepted.
  - [ ] OAuth/OIDC boundaries, if accepted.
- [ ] **Close the operations hardening epic** after its remaining open children
      are resolved ([#7](https://github.com/ntrp/project-mema/issues/7)).
  - [x] Durable sessions are complete via
        [#43](https://github.com/ntrp/project-mema/issues/43).
  - [x] Secret redaction is complete via
        [#44](https://github.com/ntrp/project-mema/issues/44).
  - [x] Filesystem hardening is complete via
        [#47](https://github.com/ntrp/project-mema/issues/47).
  - [x] External media-tool hardening is complete via
        [#48](https://github.com/ntrp/project-mema/issues/48).
  - [ ] The full backup workflow, advanced integrations decision and guided tour remain open.

### Anime metadata and correction workflows

The storage/matching foundation from
[#30](https://github.com/ntrp/project-mema/issues/30) and the AniList and AniDB
providers from [#70](https://github.com/ntrp/project-mema/issues/70) and
[#71](https://github.com/ntrp/project-mema/issues/71) are implemented. These
user-facing correction workflows remain:

- [ ] **User-editable anime aliases** — add/edit/delete/disable user aliases
      without losing provider-derived values; define how aliases affect search
      and matching ([#68](https://github.com/ntrp/project-mema/issues/68)).
- [ ] **Anime provider-conflict review UI** — show TMDB/TVDB/AniList/AniDB
      disagreements and let users select canonical values while preserving
      source data ([#69](https://github.com/ntrp/project-mema/issues/69)).
- [x] **AniList metadata provider** — search/details, aliases, artwork, dates,
      mappings, rate-limit/auth policy, and fixtures
      ([#70](https://github.com/ntrp/project-mema/issues/70)).
- [x] **AniDB metadata provider** — title-dump search, AID details,
      absolute-number hints, mappings, specials/OVA policy,
      caching/credentials, and fixtures
      ([#71](https://github.com/ntrp/project-mema/issues/71)).
- [ ] **Manual anime numbering overrides** — correction workflow for provider
      mappings, split seasons, specials, OVAs, and complex series numbering
      ([#72](https://github.com/ntrp/project-mema/issues/72)).

### First-start experience

- [ ] **Skippable guided tour** — per-user bottom-left stepper covering core
      routes, with skip/finish/restart state and responsive/error behavior
      ([#74](https://github.com/ntrp/project-mema/issues/74)).

### DLNA follow-up

- [ ] **Optional Mema MediaRenderer mode** — decide whether Mema should advertise
      as a renderer and identify a supported local playback target before any
      implementation ([#140](https://github.com/ntrp/project-mema/issues/140)).

## Deferred or conditional product ideas

These are mentioned by draft PRDs but are not committed backlog items. They need
a product decision before implementation.

- [ ] **Generic profile rule engine** — the desired-state PRD explicitly defers
      a full rule engine until the profile model is stable
      (`docs/prd/media-profile-desired-state.md`).
- [ ] **Custom formats as first-class target rows** — the rollup PRD keeps
      custom formats as an upgrade layer unless a future model explicitly
      attaches them to targets
      (`docs/prd/target-satisfaction-and-media-state-rollup.md`).
- [ ] **Additional future profile fields and policies** — preserve
      extensibility, but only add fields backed by a concrete user need and
      fulfillment strategy.

## Documentation and planning gaps

- [x] **Update implemented PRD statuses** — reconciled all six PRDs with the
      application on 2026-07-24, including delivered scope, implementation
      evidence, and explicit remaining boundaries.
- [x] **Reconcile DLNA architecture wording** — delivered by
      [#143](https://github.com/ntrp/project-mema/issues/143); the architecture
      now describes the implemented profile storage, matching, overrides,
      diagnostics, settings UI, and delivery behavior.
- [x] The [operations epic](https://github.com/ntrp/project-mema/issues/7)
      records completed foundations. Its remaining-work list still references
      closed items. Use the linked issues for current status.
- [x] The anime correction issues have acceptance criteria and the `ready` label.
- [x] The [preview milestone](https://github.com/ntrp/project-mema/milestone/1)
      records release criteria and deferred work.
- [ ] **Keep this PM inventory current** whenever an issue closes, a limitation
      is accepted/deferred, or a user-facing capability changes.

## Implemented work that should not be mistaken for missing work

The reconciled PRDs record these broad epics as implemented. Do not reopen them
without a new, specific gap.

- [x] Full DLNA/UPnP server epic and child stories #89–#108
      ([#88](https://github.com/ntrp/project-mema/issues/88)).
- [x] Renderer profiles, device overrides, diagnostics, compatibility tests, and
      control-point client contracts.
- [x] Target satisfaction, DB-backed facts, rollups, wanted rows, fulfillment
      jobs, API/UI, tests, and docs through child issues #123–#137
      ([#122](https://github.com/ntrp/project-mema/issues/122)).
- [x] Anime provider mapping/alias/numbering storage and matching foundation
      ([#30](https://github.com/ntrp/project-mema/issues/30)), plus AniList and
      AniDB metadata providers ([#70](https://github.com/ntrp/project-mema/issues/70),
      [#71](https://github.com/ntrp/project-mema/issues/71)); only the three
      correction workflows above remain.
