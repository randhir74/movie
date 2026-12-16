# <Feature name> — technical design

> Status: **Awaiting approval** · Author: Claude · Date: <YYYY-MM-DD> · Slug: `<slug>`
> Related product spec: `docs/product/<...>.md` · Domain: `backend/internal/<domain>/`

## 1. Use case

<One paragraph: what this is and why it matters.>

**User stories**
- As a <role>, I can <action> so that <outcome>.
- As a <role>, I can <action> so that <outcome>.

**Functional requirements**
1. <testable statement>
2. <testable statement>

**Non-functional requirements**
- Scale / latency: <...>
- Auth: <who can call this>
- Idempotency / consistency: <...>

**Scope**
- In scope: <...>
- Out of scope: <...>

## 2. Table structure / data model

### `<entity_name>`  (model: `backend/internal/<domain>/models/<file>.go`)

Structure block (line-by-line; `-` private/internal, `+` exported, `Type?` nullable):

```
class <Entity>:
    - id: uuid
    - <field>: <type>
    - createdAt: timestamptz

    + <Entity>()
    + <method>(<args>) -> <returnType>      // <what it returns>
```

DB detail:

| Column | Type | Constraints | Notes |
| --- | --- | --- | --- |
| id | uuid / bigint | PK | |
| <col> | <type> | not null / unique / FK -> <table>.<col> | |
| created_at | timestamptz | not null, default now() | |

**Relationships:** <1:N / N:M, join tables>
**Indexes:** `idx_<table>_<cols>` — serves `<which query>`.
**Migrations:** <new tables/columns>
**Decisions:** <soft delete? denormalization? why>

## 3. Functions and modules

**Call flow (first function invoked → down):**

```
HTTP <METHOD> /<path>
  -> <Controller>.<Handler>()        // entry point, invoked first
     -> <Service>.<Method>()          // business logic
        -> <Repository>.<Method>()    // data access
           -> DB
```

### Module: `<Service>`  (file: `backend/internal/<domain>/service/<file>.go`)

Structure block:

```
class <Service>:
    - <dependency>: <Repository>
    - clock: () -> time        // injected, for testable time

    + <method>(<args>) -> <returnType>      // <note>
    - <helper>(<args>) -> <returnType>      // pure, unit-tested
```

Then, per function in call order, a Core-logic block and an Edge-cases block:

```
Core logic (<Method>):
    <action one, naming the real call e.g. repo.Insert(...)>
    <action two>
    Return <result>
```

```
Edge cases (reject before touching state):
    <already-in-terminal-state check>
    <permission / wrong actor>
    <invalid / not found / duplicate — say which layer rejects it>
```

<repeat the Core-logic + Edge-cases blocks per function, in call order>

**Module organization / reuse:** <which helpers go to `utils/` or `shared/` so they are reusable and
unit-testable on their own>

## 4. API structure

| Method | Path | Auth | Request body | Success | Handler |
| --- | --- | --- | --- | --- | --- |
| POST | /api/<...> | Bearer | `{ field: type (required, rule) }` | 201 | `<Controller>.<Handler>` |

## 5. Response examples (different payloads)

**Success (201)**
```json
{ }
```

**Validation error (422)**
```json
{ }
```

**Unauthorized (401)** / **Forbidden (403)**
```json
{ }
```

**Not found (404)**
```json
{ }
```

**Conflict / idempotent replay**
```json
{ }
```

## 6. Test cases and edge cases

**Unit**
- [ ] `<Test name>` — <case>

**Integration / API**
- [ ] <one per response case above>

**Idempotency**
- [ ] Same request sent twice -> one effect / safe response.

**Edge cases**
- [ ] empty · max length · boundary · missing optional · invalid id · concurrent · pagination

**Frontend (if UI)**
- [ ] Back/forward navigation does not break the page or leave stale state.
- [ ] Refresh / deep link restores state from the URL.
- [ ] Double-submit prevented; loading + error states render.

## 7. What gets built on approval
- <bullet list of files/changes>
- Implemented following the `clean-code` skill.
