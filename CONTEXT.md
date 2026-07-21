# Novel Platform

This context defines the domain language for a platform that combines novel discovery and cataloging with an in-platform reading experience.

**Catalog**:
The curated collection of Novel metadata and Published Translation information that Readers use to discover stories.
_Avoid_: Database when referring to the Reader-facing collection.

**Reading experience**:
The Reader-facing flow from a Translation's Published Chapter list into ordered Published Chapter content.
_Avoid_: Reading progress, which is an authenticated Reader account feature outside the first vertical slice.

## Scope

**Novel**:
The canonical story work represented in the catalog, independent of any language-specific text.
_Avoid_: Book or series until their distinctions are explicitly defined.

**Translation**:
A language-specific version of a Novel written in a target language, with its own ordered chapter content and publication state.
_Avoid_: Novel, release, or chapter.

**Original language**:
The language in which a Novel was originally created.
_Avoid_: Target language.

**Target language**:
The language used by a Translation to present a Novel to Readers.
_Avoid_: Original language.

**Release**:
A recorded publication or update of a Translation that identifies the chapter content made available at a point in time, along with its attribution and source.
_Avoid_: Chapter or Translation.

**Translation Group**:
A named organization or team credited with producing one or more Translations or Releases, represented in the catalog as a reusable entity.
_Avoid_: Publisher or individual Reader.

## People and access

**Reader**:
A person who browses, searches, or reads Novel content; authentication is not required for these actions.
_Avoid_: User when referring specifically to a person consuming content.

**Reader account**:
An authenticated identity that can follow Translations, save bookmarks, record reading progress, and receive notifications.
_Avoid_: User account when the identity belongs to a Reader.

## Publication

**Publication state**:
The lifecycle of cataloged content: `Draft`, `Published`, or `Archived`. Only `Published` content is available to Readers.
_Avoid_: Status when referring specifically to editorial visibility.

**Follow**:
A Reader account's subscription to a Translation for update notifications.
_Avoid_: Bookmark or reading progress.

**Reading progress**:
The latest chapter a Reader account has read in a Translation, updated automatically and used to resume reading. Character-level position is outside the MVP.
_Avoid_: Follow, bookmark, or reading status.

**Bookmark**:
A chapter-specific marker manually saved by a Reader account within a Translation, independent of automatic reading progress.
_Avoid_: Follow or reading progress.

**Chapter**:
An ordered unit of readable content within a Translation, identified by a flexible display label and a stable reading order. A Chapter may be a regular chapter, prologue, interlude, or extra.
_Avoid_: Release, which records a publication event rather than content.

**Notification**:
An in-app unread item created when a followed Translation receives a new Release. Email and push notifications are outside the MVP.
_Avoid_: Release, which is the event that causes the notification.

## Community boundaries

**Reader-generated content**:
Public ratings, reviews, comments, and discussions created by Reader accounts. This is outside the MVP; public content is managed by the Editorial team.
_Avoid_: Editorial content.

**Editorial team**:
The Editors responsible for creating and maintaining all Novel metadata and chapter content in the MVP.
_Avoid_: Contributor, moderator, or Reader-generated content.

**Admin**:
A staff member responsible for managing Reader accounts and editorial permissions.
_Avoid_: Editor when referring specifically to content authorship.

**Editor**:
A staff member responsible for creating and maintaining Novel, Translation, Chapter, and Release content.
_Avoid_: Admin when referring specifically to content authorship.

## Catalog status

**Novel status**:
The status of the canonical story work, such as ongoing, completed, or on hiatus.
_Avoid_: Translation status or Publication state.

**Translation status**:
The status of a specific Translation, such as active, completed, or dropped, independent of the Novel status.
_Avoid_: Novel status or Publication state.

**Creator**:
A person credited with creating a Novel, such as an author or artist, represented once and linked to many Novels with a role.
_Avoid_: Translation Group, which credits translated content rather than the original work.

## Catalog taxonomy

**Genre**:
An Editor-managed broad category used for primary Novel classification and filtering.
_Avoid_: Tag when referring to a broad classification.

**Tag**:
An Editor-managed descriptive label that captures a specific characteristic of a Novel beyond its Genre.
_Avoid_: Genre when referring to a descriptive characteristic.

**Canonical title**:
The primary title chosen by the Editorial team to identify a Novel in the catalog.
_Avoid_: Alternate title.

**Alternate title**:
Another title by which the same Novel is identified, optionally associated with a language or source.
_Avoid_: Separate Novel.
