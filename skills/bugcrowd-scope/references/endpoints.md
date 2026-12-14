# Public engagement JSON shapes

Everything below answers `GET` without credentials. Keep the browser-like User-Agent; some hosts reject empty ones.

## `/engagements/{code}/changelog.json`

```json
{ "changelogs": [
  { "id": "fc3310d2-…", "publishedAt": "2026-11-13T10:41:12.613Z",
    "tags": "targets", "changelogState": "Latest", "publishedBy": "customer",
    "changelogShowUrl": "/engagements/vinted-uab-mbb/changelog/fc3310d2-…" }
] }
```

The current version is the one whose `changelogState` is `"Latest"`.

## `/engagements/{code}/changelog/{version-id}.json`

Only the fields the scope document needs:

```
id                    version id
statusLabel           "In progress"
lastTransitionAt      when the status changed (the UI shows this under the status)
data.brief.name
data.brief.tagline
data.brief.description            HTML
data.brief.targetsOverview        HTML — includes tables such as "VRT Adjustments"
data.brief.additionalInformation  HTML
data.brief.safeHarborStatus.status
data.brief.collaborationEnabled   bool
data.engagement.code / state / startsAt / endsAt
data.scope[]                      target groups, see below
data.resources[]                  brief attachments (metadata)
```

Each `data.scope[]` element:

```
id, name, description, inScope, sortOrder
rewardRange      { p1MinCents, p1MaxCents, … p5MaxCents }   (cents)
rewardRangeData  { "1": …, "2": … }                         same values, keyed
targets[]        see below
```

Each target:

```
id            target uuid (this is the key that matches the Hacker API's in_scope[].id)
uri           the real URL, e.g. "https://news.vinted.com" — the only place it exists
name          display name, e.g. "News Vinted"
category      website | api | android | ios | network | …
ipAddress
description
tags[]        { id, name } — the chips shown on the page
sortOrder
```

## `/engagements/{code}/statistics`

```json
{ "rewardedVulnerabilities": 21, "averagePayout": "$757.35",
  "validSubmissionCount": null, "validationWithin": "13 days" }
```

## `/engagements/{code}/announcements.json?preview=true`

```json
{ "announcements": [ { "id": "…", "title": "…", "body": "<p>…", 
    "publishedAt": "2026-09-30T13:32:14.605Z",
    "publishedBy": { "name": "llamasoles", "imageUrl": "…" } } ] }
```

## Hacker API equivalents (need the token)

```
GET /v1/engagements                      list; omit limit to return everything
GET /v1/engagements/{id}                 engagement by uuid
GET /v1/engagements/{id}/scope           bare object, no "data" wrapper
GET /v1/engagements/{id}/brief           bare object; ?version_id= for history
GET /v1/engagements/{id}/brief/versions  paginated, default 25, max 100
```

`in_scope[]` carries `id, type, value, description, target_group_name,
target_group_description, categories[], reward_range` — and no URI. `vrt_exclusions[]`
carries the rules the public page does not expose as a section.
