# Product Blueprint: Film & Entertainment Social Platform

> **Working name:** Filmera (not final)\
> **Product vision:** A social and professional platform for the film
> and entertainment industry.

This document consolidates the product vision, user groups, features,
development phases, business model, technology direction, launch
strategy, risks, and immediate MVP scope discussed so far.

------------------------------------------------------------------------

## 1. Product Vision

The product combines three familiar platform experiences:

-   **Instagram:** Social networking, short videos, profiles, followers,
    likes, comments, and sharing.
-   **YouTube:** Video publishing, creator channels, and long-form
    content.
-   **LinkedIn:** Professional identities, networking, portfolios,
    collaborations, and opportunities.

The product should not simply be a copy of these platforms. Its focus is
the **film and entertainment ecosystem**.

It should help:

-   Actors showcase their talent.
-   Directors publish films and behind-the-scenes content.
-   Cinematographers and editors showcase their work.
-   Writers connect with directors and production houses.
-   Filmmakers discover talent and collaborators.
-   Film enthusiasts discover creators and watch entertainment content.

### Long-term vision

Become a digital ecosystem where film talent is discovered, creators
build their identity, professionals collaborate, and audiences engage
with the entertainment industry.

------------------------------------------------------------------------

## 2. Target Users

There are two broad user groups: regular viewers and
creators/professionals.

### 2.1 Regular users

People who primarily consume content, such as:

-   Movie and entertainment enthusiasts.
-   People interested in acting and filmmaking.
-   Fans of actors and directors.
-   Viewers of short films, interviews, and behind-the-scenes content.

They should be able to:

-   Register and create a profile.
-   Browse and watch videos.
-   Follow creators.
-   Like, comment on, save, and share videos.
-   Search for videos and creators.
-   Discover new talent.
-   Eventually subscribe to creators or platform memberships.

### 2.2 Creators and industry professionals

Potential creator categories include:

-   Actors and aspiring actors.
-   Directors and independent filmmakers.
-   Cinematographers.
-   Screenwriters.
-   Theatre artists.
-   Video and entertainment creators.
-   Producers.
-   Editors.
-   Casting directors.
-   Musicians and choreographers.
-   Makeup artists and other film professionals.

Creators should be able to publish content, build a portfolio, grow an
audience, and eventually monetise their work.

------------------------------------------------------------------------

## 3. Creator Onboarding and Approval

Anyone should be able to register and browse the platform. Initially,
publishing privileges should be available only to approved creators.

### 3.1 Creator application journey

1.  User signs up.
2.  User applies for creator access.
3.  User selects a creator category and submits profile information.
4.  User provides a bio, portfolio, and relevant social-media links.
5.  The platform team reviews the application.
6.  The application is approved, rejected, or returned for more
    information.
7.  Approved users receive creator privileges.
8.  The creator can upload and publish content.

### 3.2 Suggested application information

-   Full name and username.
-   Profile photo.
-   Creator category.
-   Bio and experience.
-   Instagram, YouTube, or portfolio links.
-   Work samples or showreel.
-   Optional introduction video.
-   Identity verification when required.

### 3.3 Review criteria

Evaluate:

-   Authenticity.
-   Portfolio quality.
-   Relevance to film and entertainment.
-   Originality and ownership rights.
-   Professional conduct.
-   Content suitability.

Do not make follower count a mandatory condition. A new actor with a
strong portfolio may be more relevant than an established social-media
account with no relevant work.

### 3.4 Keep approval and identity verification separate

Creator approval means the platform has accepted the user's application
to publish as a creator. Identity verification means the person's
identity or authenticity has been checked. A verified badge should not
simply mean that someone has creator privileges.

------------------------------------------------------------------------

## 4. Main Product Modules

### 4.1 User accounts and profiles

Every user has a profile.

**Regular user profile:**

-   Profile picture.
-   Name and username.
-   Bio.
-   Followers and following.
-   Saved videos.

**Creator profile can additionally include:**

-   Creator category.
-   Professional bio.
-   Portfolio and showreels.
-   Published videos.
-   External social-media links.
-   Professional experience and project credits.
-   Contact or collaboration options.

### 4.2 Video publishing and consumption

Video is the most important part of the initial product.

The initial duration bands proposed are:

  Category           Duration
  ---------- ----------------
  Shorts       20--30 seconds
  Medium        5--15 minutes
  Long         20--30 minutes
  Extended        45+ minutes

These are duration bands, not content types. Keep duration, content
type, and access level as separate concepts.

Possible content types:

-   Acting reels.
-   Short films.
-   Behind-the-scenes footage.
-   Interviews.
-   Auditions.
-   Film reviews.
-   Tutorials.
-   Making-of documentaries.
-   Vlogs.
-   Film projects.

A video may also have metadata such as title, description, creator,
category, language, thumbnail, duration, visibility, and publication
date.

### 4.3 Social engagement

Initial social features:

  Feature           Purpose
  ----------------- -----------------------------------
  Follow/unfollow   Build relationships with creators
  Like              Express appreciation
  Comment           Discuss content
  Share             Distribute videos
  Save              Bookmark videos
  Search            Discover creators and videos
  Report            Flag inappropriate content

Notifications for follows, comments, and other interactions can be
included as the product develops.

### 4.4 Feed and discovery

Start with a simple feed. It can combine:

1.  Recent videos from approved creators.
2.  Popular videos.
3.  Content from followed creators.
4.  Categories and discovery pages.
5.  Basic trending content.

Do not build a complex machine-learning recommendation system before
there is enough real viewing and engagement data.

Later, ranking can use:

-   Watch duration.
-   Completion rate.
-   Likes.
-   Shares.
-   Saves.
-   Follows after watching.
-   Negative feedback.

The recommendation system should give new creators a reasonable
opportunity to be discovered instead of promoting only already-popular
accounts.

### 4.5 Professional networking

This is the LinkedIn-like part of the product and should be introduced
after the core video platform is working.

Potential features:

-   Professional portfolios.
-   Experience and project credits.
-   Skills and specialisations.
-   Collaboration requests.
-   Casting calls.
-   Job and opportunity listings.
-   Search filters for professionals.
-   Professional connections.

**Example:** A production house looking for a cinematographer in
Bengaluru can search the platform, explore portfolios, watch previous
work, and contact suitable candidates.

### 4.6 Administration and moderation

An internal admin panel is required from the first release, even if it
is basic.

Admin capabilities:

-   Review creator applications.
-   Approve or reject applications.
-   Review reported content.
-   Remove inappropriate videos.
-   Handle copyright complaints.
-   Suspend accounts.
-   Manage content categories.
-   Feature selected creators and videos.

------------------------------------------------------------------------

## 5. Development Roadmap

Build the product in phases. Each phase should create value without
requiring every future feature to be built upfront.

### Phase 0 --- Product foundation and validation

**Goal:** Validate the problem and define the initial product before
committing to a large build.

Activities:

-   Finalise the product name and branding.
-   Define user journeys.
-   Choose initial creator categories.
-   Define creator approval and moderation rules.
-   Speak with potential creators and viewers.
-   Validate whether creators will publish and viewers will return.
-   Define MVP requirements and exclusions.
-   Prepare an initial creator acquisition plan.

A useful early experiment could involve conversations with 20--30
potential creators and a smaller group of viewers. Treat this as a
learning target, not a guaranteed benchmark.

### Phase 1 --- Social video platform (MVP)

**Goal:** Allow users to discover creators, watch videos, and interact
with content. Allow approved creators to publish videos.

#### Regular user functionality

-   Registration and login.
-   Profile management.
-   Browse videos.
-   View creator profiles.
-   Follow and unfollow creators.
-   Like and comment.
-   Save and share videos.
-   Search creators and videos.

#### Creator functionality

-   Apply for creator privileges.
-   Create a creator profile.
-   Upload videos.
-   Add title, description, thumbnail, category, and language.
-   Publish and unpublish videos.
-   View basic engagement statistics.

#### Admin functionality

-   Admin dashboard.
-   Review creator applications.
-   Approve or reject creators.
-   Review reported videos.
-   Remove content.
-   Suspend users when necessary.

#### Viewer journey

1.  Sign up.
2.  Open the home feed.
3.  Discover a creator.
4.  Watch a video.
5.  Like, comment, save, or follow.
6.  Return to discover more content.

#### Creator journey

1.  Sign up.
2.  Apply for creator privileges.
3.  Get approved.
4.  Upload a video.
5.  Video is processed and checked according to moderation rules.
6.  Publish the video.
7.  Build followers and an audience.

#### Suggested MVP exclusions

Do not include these in the first release:

-   Paid memberships.
-   Creator payouts.
-   Casting marketplace.
-   Film crowdfunding.
-   Celebrity events.
-   Complex AI recommendation engine.
-   Merchandise marketplace.
-   Advertising infrastructure.

These are future opportunities, not MVP requirements.

### Phase 2 --- Creator and professional ecosystem

**Goal:** Make the platform useful for professional discovery and
collaboration, not just video consumption.

Potential features:

-   Professional portfolios.
-   Project credits and experience.
-   Skills and specialisations.
-   Collaboration requests.
-   Casting calls.
-   Job and opportunity listings.
-   Professional connections.
-   Advanced search and filters.

### Phase 3 --- Creator monetisation

**Goal:** Let creators earn from their audience after the platform has
sufficient engagement.

Potential features:

-   Creator subscriptions.
-   Exclusive content.
-   One-time purchases of exclusive content.
-   Paid live sessions.
-   Creator merchandise.
-   Brand partnerships.
-   Payment collection and creator payouts.

Creators can set their own prices and define benefits within platform
policies.

Example membership structure:

  Tier      Example benefits
  --------- ------------------------------------------------------------
  Free      Public videos and updates
  Basic     Exclusive short videos and photos
  Premium   Behind-the-scenes content, extended videos, and interviews
  VIP       Live sessions, Q&As, and selected interactions

These are illustrative tiers, not a fixed pricing decision.

#### Illustrative revenue example

Suppose a creator has 1,000 paying subscribers at ₹199 per month:

-   Gross subscription revenue: ₹1,99,000.
-   Hypothetical platform commission at 10%: ₹19,900.
-   Creator share: ₹1,79,100.

This is before payment fees, taxes, refunds, and other applicable
deductions. The 10% commission is only an example, not a final policy.

### Phase 4 --- Platform-wide membership

**Goal:** Offer a curated subscription to the overall platform, separate
from subscriptions to individual creators.

Possible membership levels:

  -----------------------------------------------------------------------
  Tier                                Example experience
  ----------------------------------- -----------------------------------
  Silver                              Standard behind-the-scenes content,
                                      photos, and short clips

  Gold                                Extended BTS, interviews, and
                                      discussions

  Platinum                            Making-of documentaries, early
                                      screenings, and live sessions

  Diamond                             Premium content and selected
                                      exclusive experiences
  -----------------------------------------------------------------------

Membership value should depend on:

-   Exclusivity.
-   Content quality.
-   Depth of access.
-   Behind-the-scenes access.
-   Interaction with artists.
-   Experiences.

It should not be based only on the number of movies available.

**Keep the two subscription products separate:**

  -----------------------------------------------------------------------
  Creator membership                  Platform membership
  ----------------------------------- -----------------------------------
  Subscription to an individual       Subscription to the overall
  creator                             platform

  Creator defines the benefits        Platform curates the benefits

  Revenue is shared with the creator  Platform earns membership revenue,
                                      subject to content costs and
                                      licensing
  -----------------------------------------------------------------------

### Phase 5 --- Events and fan experiences

**Goal:** Connect audiences with creators and entertainment
professionals.

Potential features:

-   Meet-and-greet events.
-   Virtual interactions.
-   Live Q&A sessions.
-   Online games and activities.
-   Movie premieres.
-   Private screenings.
-   Set visits, where permitted.
-   Creator workshops.

An earlier idea was to make some annual experiences available to a
limited portion of members, potentially around 10%. If pursued,
eligibility and selection must be transparent. Do not promise celebrity
attendance until agreements are confirmed.

### Phase 6 --- Film campaigns and reward crowdfunding

**Goal:** Let audiences support independent film projects in exchange
for clearly defined non-financial rewards.

This is related to the original FilmXFund idea. The earlier concept of
collecting public money in exchange for a share of film profits was set
aside because of significant regulatory complexity.

A reward-based campaign could offer:

  Contribution   Illustrative reward
  -------------- ---------------------------
  ₹199           Digital thank-you card
  ₹499           Exclusive BTS access
  ₹999           Premiere invitation
  ₹2,499         Name in supporter credits

Supporters receive defined rewards, not financial returns.

Do not promise equity, profit sharing, box-office returns, or investment
repayment through this model.

Reward crowdfunding is not automatically free from regulation. Obtain
Indian legal and tax advice before launching campaigns. Consider
consumer protection, refunds, GST, copyright, payment arrangements, and
applicable FCRA/FEMA requirements.

### Phase 7 --- Scale and ecosystem expansion

**Goal:** Expand once the platform has meaningful users, creators, and
engagement.

Potential opportunities:

-   AI-powered discovery.
-   Advanced personalised recommendations.
-   Advertising.
-   Brand collaborations.
-   Merchandise marketplace.
-   Production-house partnerships.
-   Talent discovery tools.
-   Advanced creator analytics.
-   Regional-language communities.
-   International creator communities.

------------------------------------------------------------------------

## 6. Business Model

Potential revenue streams and their likely introduction phases:

  Revenue stream                Suggested phase   Revenue source
  ----------------------------- ----------------- ---------------------------------
  Creator subscriptions         Phase 3           Platform commission
  Exclusive content purchases   Phase 3           Transaction commission
  Platform membership           Phase 4           Monthly or annual subscriptions
  Events and tickets            Phase 5           Ticketing fees or margins
  Reward campaigns              Phase 6           Campaign/service fees
  Brand partnerships            Later             Sponsorship revenue
  Merchandise                   Later             Sales commission
  Advertising                   At scale          Advertising revenue

**Recommendation:** Do not try to monetise everything immediately. First
create a platform where creators consistently publish interesting
content and viewers repeatedly return.

------------------------------------------------------------------------

## 7. Product Differentiation

Simply allowing people to upload videos is not enough. The platform
needs to offer value that creators and viewers cannot easily get from
using existing platforms alone.

Five potential pillars:

1.  **Film-focused discovery:** Content and people are organised around
    cinema, filmmaking, and entertainment.
2.  **Emerging talent discovery:** Aspiring actors, directors, and
    filmmakers can showcase their work without needing an existing large
    audience.
3.  **Professional opportunities:** Talent can find collaborators,
    casting calls, projects, and industry connections.
4.  **Creator monetisation:** Creators can build a paying community and
    monetise exclusive content.
5.  **Fan experiences:** Audiences can connect with creators through
    screenings, Q&As, meet-and-greets, and exclusive experiences.

The first three pillars are particularly important to the platform's
long-term positioning.

------------------------------------------------------------------------

## 8. Launch and User Acquisition Strategy

Marketing and creator acquisition should begin before the product is
fully built.

### Step 1 --- Start with emerging creators

Target:

-   Aspiring actors.
-   Theatre artists.
-   Independent filmmakers.
-   Short-film creators.
-   Film students.
-   Cinematographers.
-   Small entertainment YouTubers.

Established celebrities may not join a new platform without a compelling
reason.

### Step 2 --- Give creators a reason to join

Initially offer:

-   Free creator accounts.
-   Free public video publishing.
-   Good creator profiles.
-   Visibility and discovery.
-   Early creator recognition.
-   No mandatory follower threshold.

The platform must provide real value, not merely another place to upload
videos.

### Step 3 --- Bring viewers

Potential audiences:

-   Film enthusiasts.
-   Students interested in acting.
-   Fans of emerging artists.
-   Independent cinema viewers.
-   People interested in filmmaking.

### Step 4 --- Build repeat usage

Measure whether people return, follow creators, and watch multiple
videos.

An initial validation target could be 20--30 creators and 1,000 users.
Treat these as experiments, not guaranteed benchmarks.

### Step 5 --- Approach established creators

Once the platform has traction, approach known actors, directors, and
creators with evidence of:

-   Active audience.
-   Engagement.
-   Creator growth.
-   Monetisation potential.
-   Professional opportunities.

This is a stronger pitch than simply asking them to join a new platform.

------------------------------------------------------------------------

## 9. Technology and Architecture

Start with a **Go modular monolith** rather than microservices.

### 9.1 Suggested technology stack

  Layer                    Suggested technology
  ------------------------ ----------------------------------------------
  Backend                  Go
  Database                 PostgreSQL
  Cache                    Redis
  API                      REST
  Video infrastructure     Mux or Cloudflare Stream
  File and image storage   Object storage or video provider
  Authentication           Secure session or token-based authentication
  Notifications            Email, push, and in-app
  Background jobs          Go workers initially
  Deployment               Docker and cloud infrastructure
  Monitoring               Grafana and application monitoring

### 9.2 Initial backend modules

-   Authentication.
-   User profiles.
-   Creators.
-   Videos.
-   Feed.
-   Interactions.
-   Moderation.
-   Notifications.

### 9.3 High-level architecture

``` text
Web / Mobile Client
(Viewer, Creator, Admin)
          |
          v
     Go Backend
  Modular Monolith
          |
   +------+------+
   |             |
   v             v
PostgreSQL     Redis
   |
   +--------------------------+
                              |
                              v
                    External Video Provider
                  (Upload, Storage, Encoding,
                    Thumbnails and Playback)
```

### 9.4 Video upload workflow

Do not store video binaries in PostgreSQL or proxy large uploads through
the Go server.

Recommended flow:

1.  Backend authorises the creator's upload.
2.  Backend generates a direct-upload URL from the video provider.
3.  Browser uploads directly to the provider.
4.  Provider processes and transcodes the video.
5.  Provider sends processing status through a webhook.
6.  Backend updates video status.
7.  Video becomes available after required moderation checks.
8.  Client plays the video through the provider.

Evaluate Mux and Cloudflare Stream based on pricing, upload experience,
encoding, playback, signed access, and expected usage.

### 9.5 Architecture evolution

-   Phase 1: Go modular monolith.
-   Phase 2: Add professional networking modules.
-   Phase 3: Add payments, subscription entitlements, and payout
    workflows.
-   Phase 4: Add content access control and membership management.
-   Phase 5: Add event booking and ticket management.
-   Phase 6: Add campaigns, contributions, and reward fulfilment.
-   Phase 7: Extract services only when scale or operational needs
    justify it.

Do not create microservices for every feature from day one.

------------------------------------------------------------------------

## 10. Business and Legal Considerations

As the platform grows, account for the following:

  -----------------------------------------------------------------------
  Area                                Considerations
  ----------------------------------- -----------------------------------
  Content rights                      Creator ownership, music rights,
                                      footage, and performer permissions

  Privacy                             Personal data collection,
                                      retention, and user consent

  Moderation                          Reporting, takedowns, and
                                      inappropriate content

  Payments                            Payment gateway and applicable
                                      payment regulations

  Subscriptions                       Renewals, cancellations, and
                                      refunds

  Tax                                 GST, income tax, and creator
                                      payouts

  Events                              Talent agreements, venues,
                                      cancellations, and liability

  Crowdfunding                        Consumer protection, FCRA/FEMA, and
                                      legal classification

  Copyright                           Complaint handling and repeat
                                      infringement
  -----------------------------------------------------------------------

These considerations should be designed into the platform progressively.
Obtain qualified Indian legal and tax advice before introducing paid
services, campaigns, or events.

------------------------------------------------------------------------

## 11. Immediate V1 Development Checklist

The following is the recommended first-release scope.

### Authentication

-   [ ] User registration and login.
-   [ ] User profile management.

### Creator onboarding

-   [ ] Creator application.
-   [ ] Admin approval and rejection.
-   [ ] Creator profile.

### Video platform

-   [ ] Direct video upload.
-   [ ] Video processing and playback.
-   [ ] Video metadata and thumbnails.
-   [ ] Publish and unpublish videos.

### Social features

-   [ ] Home feed.
-   [ ] Follow and unfollow.
-   [ ] Like and comment.
-   [ ] Save and share.
-   [ ] Search creators and videos.

### Administration

-   [ ] Admin dashboard.
-   [ ] Review reported videos.
-   [ ] Remove content and suspend users.

### Explicitly out of scope for V1

-   Paid memberships.
-   Creator payouts.
-   Casting marketplace.
-   Film crowdfunding.
-   Celebrity events.
-   Complex AI recommendation engine.
-   Merchandise.
-   Advertising infrastructure.

------------------------------------------------------------------------

## 12. Key Business Risks

### 12.1 Chicken-and-egg problem

Creators may not join if there are no viewers. Viewers may not join if
there is no interesting content.

**Response:** Focus first on acquiring a small, relevant group of
creators who can consistently publish good content.

### 12.2 Competition with free platforms

Creators already use Instagram and YouTube. They need a compelling
reason to publish on another platform.

**Response:** Build differentiated value around professional discovery,
relevant audiences, opportunities, monetisation, and experiences.

### 12.3 Content quality

If publishing is completely unrestricted, the feed may become low
quality.

**Response:** Use creator approval and moderation, but avoid making the
process so restrictive that emerging talent cannot join.

### 12.4 Video infrastructure costs

Storage, encoding, and bandwidth can become expensive.

**Response:** Track video consumption and infrastructure costs from the
beginning. Use a video infrastructure provider and monitor usage.

### 12.5 Premature monetisation

Creators need an audience before paid memberships become attractive.

**Response:** Prioritise creator supply, viewer engagement, and
retention before launching subscriptions.

------------------------------------------------------------------------

## 13. Complete Product Vision

The platform can eventually bring together these areas:

  -----------------------------------------------------------------------
  Product area                        What it provides
  ----------------------------------- -----------------------------------
  Social network                      Profiles, followers, likes, and
                                      comments

  Video platform                      Shorts, long videos, films, and BTS

  Professional network                Portfolios, casting, and
                                      collaborations

  Creator economy                     Subscriptions and exclusive content

  Experiences and community           Events, screenings, fan
                                      interactions, and reward campaigns
  -----------------------------------------------------------------------

The long-term goal is one connected entertainment ecosystem:

-   Creators build careers.
-   Audiences discover talent.
-   Professionals find opportunities.
-   Fans connect with the people and work they love.

------------------------------------------------------------------------

## 14. Recommended Execution Order

The recommended sequence is:

1.  Build a great social video platform focused on film and
    entertainment.
2.  Become a place where emerging talent can build a professional
    identity and get discovered.
3.  Give creators tools to monetise their audience.
4.  Introduce platform-wide memberships and premium content.
5.  Build exclusive fan experiences and industry events.
6.  Explore reward-based film campaigns and broader entertainment
    services.
7.  Expand into a complete social and professional ecosystem for the
    entertainment industry.

### The first problem to solve

> Can an emerging film or entertainment creator join the platform,
> showcase their talent, get discovered, and build an audience?

If the product can solve this problem, it will have a strong foundation
for the later phases.

------------------------------------------------------------------------

## 15. Recommended Next Step: Create the V1 PRD

Before designing database schemas and APIs, create a detailed Product
Requirements Document (PRD) for V1.

The PRD should cover:

-   Exact screens and navigation.
-   Viewer and creator user journeys.
-   Functional requirements.
-   Creator approval workflow.
-   Video upload and playback workflow.
-   Feed behaviour.
-   Admin functionality.
-   V1 exclusions.
-   Acceptance criteria.

This PRD should become the development blueprint for implementing the Go
backend and client application without repeatedly changing direction.

------------------------------------------------------------------------

**Document status:** Consolidated product vision and phased roadmap.\
**Brand name:** Filmera is a temporary working name; final naming,
domain, social handle, and trademark availability have not been
verified.\
**Product status:** V1 social video platform is the immediate
development priority.
