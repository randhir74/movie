# clean-code — worked examples (Go + TypeScript)

Concrete shapes to copy. These mirror `backend/internal/user/` and the frontend `shared` package.

## Go — descriptive naming + early returns + injected clock

```go
// BAD: short names, time.Now() inline (untestable), nested happy path
func (s *svc) Create(c string, in Inp) (St, error) {
    if in.M != "" {
        st := St{Exp: time.Now().Add(24 * time.Hour)}
        return s.r.Ins(st)
    }
    return St{}, errors.New("bad")
}

// GOOD: full names, guard clause first, clock injected, typed error
type StoryService struct {
    stories StoryRepository
    clock   func() time.Time // injected; tests pass a fixed time
}

func (service *StoryService) CreateStory(ctx context.Context, creatorID string, input CreateStoryInput) (Story, error) {
    if input.MediaURL == "" {
        return Story{}, apperrors.ErrInvalidInput
    }
    publishedAt := service.clock()
    story := Story{
        CreatorID:        creatorID,
        MediaType:        input.MediaType,
        PublishedAt:      publishedAt,
        ExpiresAt:        publishedAt.Add(24 * time.Hour),
        ProcessingStatus: processingStatusFor(input.MediaType), // pure helper, unit-tested
    }
    return service.stories.Insert(ctx, story)
}

// pure, trivially testable, reusable
func processingStatusFor(mediaType string) string {
    if mediaType == MediaTypePhoto {
        return ProcessingReady
    }
    return ProcessingProcessing
}
```

## Go — table-driven test with the injected clock

```go
func TestCreateStory_ComputesExpiry24h(t *testing.T) {
    fixedNow := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
    cases := []struct {
        name      string
        input     CreateStoryInput
        wantProc  string
        wantErr   error
    }{
        {"photo is ready", CreateStoryInput{MediaURL: "u", MediaType: "PHOTO"}, "READY", nil},
        {"video processing", CreateStoryInput{MediaURL: "u", MediaType: "VIDEO"}, "PROCESSING", nil},
        {"missing media", CreateStoryInput{MediaType: "PHOTO"}, "", apperrors.ErrInvalidInput},
    }
    for _, tc := range cases {
        t.Run(tc.name, func(t *testing.T) {
            service := &StoryService{stories: &fakeStoryRepo{}, clock: func() time.Time { return fixedNow }}
            story, err := service.CreateStory(context.Background(), "creator-1", tc.input)
            if !errors.Is(err, tc.wantErr) { t.Fatalf("err = %v, want %v", err, tc.wantErr) }
            if tc.wantErr == nil && !story.ExpiresAt.Equal(fixedNow.Add(24*time.Hour)) {
                t.Errorf("expiry = %v, want +24h", story.ExpiresAt)
            }
        })
    }
}
```

## Go — mapping typed errors to the gin envelope (thin controller)

```go
func (controller *StoryController) CreateStory(c *gin.Context) {
    var request dto.CreateStoryRequest
    if err := c.ShouldBindJSON(&request); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
        return
    }
    creatorID, ok := appctx.ApprovedCreatorID(c)
    if !ok {
        c.JSON(http.StatusForbidden, gin.H{"error": "you must be an approved creator to publish a story"})
        return
    }
    story, err := controller.stories.CreateStory(c.Request.Context(), creatorID, request.ToInput())
    if errors.Is(err, apperrors.ErrInvalidInput) {
        c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
        return
    }
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create the story"})
        return
    }
    c.JSON(http.StatusCreated, dto.ToStoryResponse(story))
}
```

## TypeScript — reusable hook, idempotent mutation, no double-submit

```tsx
// shared/src/lib/hooks/use-share-content.ts
export function useShareContent(contentType: ContentType, contentId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (platform: SharePlatform) =>
      apiClient.post(`/api/${contentType}/${contentId}/shares`, { platform }),
    // react-query gives isPending; the button is disabled while in flight -> no double submit
  });
}

// in the component
const share = useShareContent("stories", storyId);
<Button disabled={share.isPending} onClick={() => share.mutate("FACEBOOK")}>
  Share to Facebook
</Button>
```

## TypeScript — zod schema + react-hook-form (validation matches the API)

```ts
export const createStorySchema = z.object({
  mediaUrl: z.string().url(),
  mediaType: z.enum(["PHOTO", "VIDEO"]),
  durationSeconds: z.number().int().positive().max(60).optional(),
});
export type CreateStoryInput = z.infer<typeof createStorySchema>;
```

## TypeScript — navigation-safe effect (cleanup, no stale state)

```tsx
useEffect(() => {
  const controller = new AbortController();
  recordStoryView(storyId, { signal: controller.signal }).catch(() => {
    /* view is fire-and-forget; never block watching */
  });
  return () => controller.abort(); // pressing back / unmount cancels; no setState after unmount
}, [storyId]);
```

## Vitest — component survives back-navigation / double action

```tsx
it("does not fire two shares on double click", async () => {
  const user = userEvent.setup();
  render(<ShareSheet contentType="stories" contentId="a3f1" />);
  const button = screen.getByRole("button", { name: /facebook/i });
  await user.dblClick(button);
  expect(postSpy).toHaveBeenCalledTimes(1); // guarded while pending
});
```
