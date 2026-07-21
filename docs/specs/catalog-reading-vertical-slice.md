# Catalog and Reading Vertical Slice

**Status: draft for `/to-spec`**

## Problem Statement

Readers need a reliable way to discover novels, compare available translations, and read published chapters in one place. The current application has a frontend shell and a demo catalog endpoint, but the catalog is not yet persisted in PostgreSQL and Readers cannot move from a Novel to a Translation and then into its Chapter content.

## Solution

Build the first persistent catalog-and-reading vertical slice. Replace demo catalog data with a PostgreSQL-backed read path, expose the catalog and reading resources through the existing versioned REST/JSON API, and connect the Vue frontend to those resources.

The slice is anonymous-reader friendly: a Reader can browse, search, filter, inspect a Novel and its Translations, and read Published Chapters without a Reader account.

## User Stories

1. As a Reader, I want to browse a catalog of Published Novels, so that I can discover stories without signing in.
2. As a Reader, I want to search by a Novel's Canonical title, Alternate title, or Creator, so that I can find a story even when I know a different name.
3. As a Reader, I want to filter Novels by Genre, Tag, Novel status, and original language, so that I can narrow the catalog to stories that match my interests.
4. As a Reader, I want the catalog to return an empty result rather than an error when no Novel matches my query, so that I can understand that the search simply has no results.
5. As a Reader, I want to open a Novel detail view, so that I can see its Canonical title, Alternate titles, synopsis, Creators, original language, status, Genres, and Tags.
6. As a Reader, I want to see every Published Translation for a Novel, so that I can choose the language and Translation Group that suit me.
7. As a Reader, I want to compare a Translation's target language, Translation Group, status, and latest Release information, so that I can choose an active reading path.
8. As a Reader, I want to open a Translation detail view, so that I can see its Published Chapters in reading order.
9. As a Reader, I want Chapter labels such as `Prologue`, `1`, `1.5`, and `Extra` to display as editorially entered, so that unusual chapter types remain understandable.
10. As a Reader, I want Chapters to follow a stable reading order independent of their display labels, so that navigation remains predictable.
11. As a Reader, I want to open a Published Chapter and read its content, so that the platform provides an in-platform reading experience.
12. As a Reader, I want to navigate to the previous or next Published Chapter, so that I can continue reading without returning to the catalog.
13. As a Reader, I want Draft and Archived content hidden from reader-facing catalog, Translation, Chapter, and Release views, so that I only encounter content the Editorial team has made available.
14. As a Reader, I want a Release to show its Translation Group attribution and source information, so that I can understand where an update came from.
15. As a Reader, I want catalog and reading pages to remain usable when the API is temporarily unavailable, so that the frontend can show a clear unavailable state instead of failing silently.
16. As an API consumer, I want catalog and reading resources under the existing `/api/v1` REST/JSON boundary, so that the Vue frontend can consume stable resource contracts.
17. As an Editor, I want the persisted model to preserve separate Novel status, Translation status, and Publication state, so that editorial visibility is not confused with the state of the original work or its Translation.

## Implementation Decisions

- Use the existing REST/JSON API boundary as the highest test seam. The frontend consumes resource responses rather than reaching into persistence details.
- Replace the current demo catalog adapter with a PostgreSQL-backed read repository. The existing relational model remains the source of truth for Novels, Alternate titles, Creators, Genres, Tags, Translations, Translation Groups, Chapters, and Releases.
- Expose these read resources under `/api/v1`:
  - `GET /novels` with search and catalog filters.
  - `GET /novels/{novelID}` for Novel details.
  - `GET /novels/{novelID}/translations` for the Novel's Published Translations.
  - `GET /translations/{translationID}` for Translation details and latest Release information.
  - `GET /translations/{translationID}/chapters` for the Published Chapter list.
  - `GET /translations/{translationID}/chapters/{chapterID}` for a Published Chapter and navigation links.
- Catalog search covers Canonical titles, Alternate titles, and Creator names. Genre, Tag, Novel status, and original language are independent filters.
- Reader-facing queries include only Published resources. A Published Translation may expose only its Published Chapters and Releases.
- A Chapter response preserves its flexible display label and stable reading order. The reading view navigates by that order rather than parsing the label.
- Unknown Novel, Translation, or Chapter identifiers return a not-found response. A valid query with no matches returns an empty collection.
- The frontend keeps the existing Vue, TypeScript, Vite, and shadcn-vue decisions. It adds catalog, Novel detail, Translation detail, and Chapter reading states without introducing a second UI framework.
- No authentication is required for this slice. Reader account features remain separate even though the database model already reserves space for them.

## Testing Decisions

- Tests verify externally observable behavior and resource visibility, not SQL shape, handler internals, or component implementation details.
- The catalog domain seam tests search and Genre/Tag/status/language filtering against representative Novels, including Alternate titles and multiple Creators.
- The REST seam tests successful collections, empty results, detail responses, chapter ordering, previous/next navigation, not-found responses, and exclusion of Draft or Archived content.
- PostgreSQL integration tests verify that the read repository maps relational catalog data into the API contract and does not leak unpublished resources. They run against the local PostgreSQL service.
- Frontend verification uses TypeScript checking, a production build, and a manual smoke path covering catalog search, Novel details, Translation selection, and Chapter reading.
- Existing API tests are the prior art for HTTP behavior; new tests should extend that boundary rather than introduce lower-level tests for framework wiring.

## Out of Scope

- Reader authentication and Reader account creation.
- Follow, Reading progress, Bookmark, and Notification behavior.
- Admin and Editor authentication, permissions, and content-management screens.
- Creating or editing Novel, Translation, Chapter, Release, Creator, Genre, Tag, or Translation Group records through the UI.
- Automated import or crawling from external sources.
- Reader-generated content such as ratings, reviews, comments, or discussions.
- Email or push notifications.
- Character-level reading position, personalized recommendations, and full-text search infrastructure beyond the catalog query.
- Deployment, billing, analytics, and moderation workflows.

## Further Notes

- The current catalog endpoint serves demo data and is the seam to replace with PostgreSQL persistence.
- The API and frontend must keep all repository artifacts in English, while direct communication with the project user may remain Vietnamese.
- After this draft is reviewed, `/to-spec` can synthesize it into a GitHub issue and apply the `ready-for-agent` label.
