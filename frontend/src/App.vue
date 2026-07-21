<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import {
  ArrowUpRight,
  Bell,
  BookOpen,
  ChevronRight,
  Search,
  Sparkles,
  UserRound,
} from '@lucide/vue'

import { Button } from '@/components/ui/button'

type ApiStatus = 'checking' | 'online' | 'offline'

type Novel = {
  id: string
  title: string
  author: string
  status: string
  latestChapter: string
  updated: string
  summary: string
  genres: string[]
  accent: string
}

const apiStatus = ref<ApiStatus>('checking')
const searchTerm = ref('')
const selectedGenre = ref('All genres')
const apiUrl = import.meta.env.VITE_API_URL ?? 'http://localhost:8080'

const genres = ['All genres', 'Fantasy', 'Romance', 'Mystery', 'Action']

const demoNovels: Novel[] = [
  {
    id: 'the-quiet-archivist',
    title: 'The Quiet Archivist',
    author: 'Mira Vale',
    status: 'Ongoing',
    latestChapter: 'Chapter 48',
    updated: 'Updated 2h ago',
    summary: 'A forbidden archive remembers every future that the kingdom tries to forget.',
    genres: ['Fantasy', 'Mystery'],
    accent: 'from-amber-100 via-orange-50 to-rose-100',
  },
  {
    id: 'glass-crown',
    title: 'Glass Crown, Iron Heart',
    author: 'Noah Ren',
    status: 'Completed',
    latestChapter: 'Chapter 126',
    updated: 'Updated yesterday',
    summary: 'An exiled heir returns to a court where every promise has a price.',
    genres: ['Romance', 'Fantasy'],
    accent: 'from-sky-100 via-cyan-50 to-indigo-100',
  },
  {
    id: 'the-last-lantern',
    title: 'The Last Lantern Keeper',
    author: 'Sora Kestrel',
    status: 'Ongoing',
    latestChapter: 'Chapter 31',
    updated: 'Updated 3d ago',
    summary: 'When the city lights go out, one keeper must guide the dead home.',
    genres: ['Mystery', 'Action'],
    accent: 'from-violet-100 via-fuchsia-50 to-pink-100',
  },
]

const displayedNovels = ref<Novel[]>(demoNovels)
const accentClasses = ['from-amber-100 via-orange-50 to-rose-100', 'from-sky-100 via-cyan-50 to-indigo-100', 'from-violet-100 via-fuchsia-50 to-pink-100']

const filteredNovels = computed(() => {
  const query = searchTerm.value.trim().toLowerCase()

  return displayedNovels.value.filter((novel) => {
    const matchesGenre = selectedGenre.value === 'All genres' || novel.genres.includes(selectedGenre.value)
    const searchableText = [novel.title, novel.author, ...novel.genres].join(' ').toLowerCase()
    return matchesGenre && (!query || searchableText.includes(query))
  })
})

const apiStatusLabel = computed(() => {
  if (apiStatus.value === 'online') return 'API connected'
  if (apiStatus.value === 'offline') return 'API offline'
  return 'Checking API'
})

async function checkApi() {
  try {
    const response = await fetch(`${apiUrl}/api/v1/health`)
    apiStatus.value = response.ok ? 'online' : 'offline'
  } catch {
    apiStatus.value = 'offline'
  }
}

async function loadCatalog() {
  try {
    const response = await fetch(`${apiUrl}/api/v1/novels`)
    if (!response.ok) return

    const payload = (await response.json()) as { data: Omit<Novel, 'accent'>[] }
    displayedNovels.value = payload.data.map((novel, index) => ({
      ...novel,
      accent: accentClasses[index % accentClasses.length],
    }))
  } catch {
    // Keep the local demo catalog available while the API is offline.
  }
}

onMounted(() => {
  void Promise.all([checkApi(), loadCatalog()])
})
</script>

<template>
  <div class="min-h-screen bg-background text-foreground">
    <header class="border-b border-border/70 bg-background/90 backdrop-blur">
      <div class="mx-auto flex max-w-7xl items-center justify-between gap-6 px-5 py-4 lg:px-8">
        <a class="flex items-center gap-3" href="/" aria-label="Novel Platform home">
          <span class="flex size-9 items-center justify-center rounded-xl bg-primary text-primary-foreground shadow-sm">
            <BookOpen class="size-5" />
          </span>
          <span class="hidden text-base font-semibold tracking-tight sm:inline">Novel Platform</span>
        </a>

        <nav class="hidden items-center gap-1 text-sm text-muted-foreground md:flex" aria-label="Primary navigation">
          <a class="rounded-lg bg-muted px-3 py-2 font-medium text-foreground" href="#discover">Discover</a>
          <a class="rounded-lg px-3 py-2 transition-colors hover:bg-muted hover:text-foreground" href="#updates">Updates</a>
          <a class="rounded-lg px-3 py-2 transition-colors hover:bg-muted hover:text-foreground" href="#genres">Genres</a>
        </nav>

        <div class="flex items-center gap-2">
          <Button variant="ghost" size="icon" aria-label="Notifications">
            <Bell class="size-4" />
          </Button>
          <Button variant="outline" size="sm">
            <UserRound class="size-4" />
            <span class="hidden sm:inline">Sign in</span>
          </Button>
        </div>
      </div>
    </header>

    <main id="discover" class="mx-auto max-w-7xl px-5 pb-16 pt-10 lg:px-8 lg:pt-16">
      <section class="relative overflow-hidden rounded-3xl bg-slate-950 px-6 py-10 text-white shadow-xl shadow-slate-950/10 sm:px-10 lg:px-14 lg:py-14">
        <div class="absolute -right-20 -top-32 size-96 rounded-full bg-amber-300/20 blur-3xl" />
        <div class="absolute -bottom-40 left-1/3 size-96 rounded-full bg-indigo-400/20 blur-3xl" />
        <div class="relative max-w-3xl">
          <div class="mb-5 inline-flex items-center gap-2 rounded-full border border-white/15 bg-white/10 px-3 py-1.5 text-xs font-medium text-slate-200">
            <Sparkles class="size-3.5 text-amber-300" />
            Your next story starts here
          </div>
          <h1 class="max-w-2xl text-4xl font-semibold tracking-tight sm:text-5xl lg:text-6xl">
            Find stories worth staying up for.
          </h1>
          <p class="mt-5 max-w-xl text-base leading-7 text-slate-300 sm:text-lg">
            Discover novels, follow translations, and pick up every chapter exactly where you left off.
          </p>

          <div class="mt-8 flex max-w-2xl flex-col gap-3 sm:flex-row">
            <label class="relative flex-1">
              <Search class="pointer-events-none absolute left-4 top-1/2 size-4 -translate-y-1/2 text-slate-400" />
              <input
                v-model="searchTerm"
                class="h-12 w-full rounded-xl border border-white/10 bg-white/10 pl-11 pr-4 text-sm text-white outline-none placeholder:text-slate-400 focus:border-amber-300/70 focus:ring-2 focus:ring-amber-300/20"
                type="search"
                placeholder="Search novels, authors, or genres"
                aria-label="Search novels, authors, or genres"
              />
            </label>
            <Button class="h-12 rounded-xl bg-amber-300 px-5 text-slate-950 hover:bg-amber-200" size="lg">
              Explore catalog
              <ArrowUpRight class="size-4" />
            </Button>
          </div>
        </div>
      </section>

      <section class="grid gap-4 py-8 sm:grid-cols-3" aria-label="Platform highlights">
        <div class="rounded-2xl border border-border bg-card p-5">
          <p class="text-3xl font-semibold tracking-tight">12k+</p>
          <p class="mt-1 text-sm text-muted-foreground">Stories to discover</p>
        </div>
        <div class="rounded-2xl border border-border bg-card p-5">
          <p class="text-3xl font-semibold tracking-tight">48k</p>
          <p class="mt-1 text-sm text-muted-foreground">Chapters cataloged</p>
        </div>
        <div class="rounded-2xl border border-border bg-card p-5">
          <p class="text-3xl font-semibold tracking-tight">214</p>
          <p class="mt-1 text-sm text-muted-foreground">Translation groups</p>
        </div>
      </section>

      <section class="flex flex-col gap-5" aria-labelledby="featured-heading">
        <div class="flex flex-col justify-between gap-4 sm:flex-row sm:items-end">
          <div>
            <p class="text-sm font-medium text-amber-600">Curated for you</p>
            <h2 id="featured-heading" class="mt-1 text-2xl font-semibold tracking-tight">Featured novels</h2>
          </div>
          <div class="flex items-center gap-3">
            <label class="sr-only" for="genre-filter">Filter by genre</label>
            <select
              id="genre-filter"
              v-model="selectedGenre"
              class="h-9 rounded-lg border border-border bg-background px-3 text-sm text-foreground shadow-sm outline-none focus:ring-2 focus:ring-ring"
            >
              <option v-for="genre in genres" :key="genre" :value="genre">{{ genre }}</option>
            </select>
            <a class="inline-flex items-center gap-1 text-sm font-medium text-muted-foreground transition-colors hover:text-foreground" href="#catalog">
              View all
              <ChevronRight class="size-4" />
            </a>
          </div>
        </div>

        <div v-if="filteredNovels.length" class="grid gap-5 lg:grid-cols-3">
          <article
            v-for="novel in filteredNovels"
            :key="novel.id"
            class="group overflow-hidden rounded-2xl border border-border bg-card shadow-sm transition-all hover:-translate-y-1 hover:shadow-lg"
          >
            <div class="flex h-36 items-end bg-gradient-to-br p-5" :class="novel.accent">
              <span class="rounded-full bg-white/75 px-2.5 py-1 text-xs font-semibold text-slate-800 backdrop-blur">
                {{ novel.status }}
              </span>
            </div>
            <div class="p-5">
              <div class="flex items-start justify-between gap-4">
                <div>
                  <h3 class="text-lg font-semibold tracking-tight">{{ novel.title }}</h3>
                  <p class="mt-1 text-sm text-muted-foreground">{{ novel.author }}</p>
                </div>
                <Button variant="ghost" size="icon-sm" :aria-label="`Open ${novel.title}`">
                  <ArrowUpRight class="size-4" />
                </Button>
              </div>
              <p class="mt-4 min-h-12 text-sm leading-6 text-muted-foreground">{{ novel.summary }}</p>
              <div class="mt-5 flex flex-wrap gap-1.5">
                <span v-for="genre in novel.genres" :key="genre" class="rounded-full bg-muted px-2.5 py-1 text-xs font-medium text-muted-foreground">
                  {{ genre }}
                </span>
              </div>
              <div class="mt-5 flex items-center justify-between border-t border-border pt-4 text-xs text-muted-foreground">
                <span>{{ novel.latestChapter }}</span>
                <span>{{ novel.updated }}</span>
              </div>
            </div>
          </article>
        </div>
        <div v-else class="rounded-2xl border border-dashed border-border px-6 py-12 text-center">
          <p class="font-medium">No novels match your search.</p>
          <p class="mt-1 text-sm text-muted-foreground">Try another title, author, or genre.</p>
        </div>
      </section>

      <section id="updates" class="mt-12 grid gap-5 lg:grid-cols-[1.4fr_0.6fr]">
        <div class="rounded-2xl border border-border bg-card p-6 sm:p-8">
          <div class="flex items-start justify-between gap-4">
            <div>
              <p class="text-sm font-medium text-amber-600">Stay in the loop</p>
              <h2 class="mt-1 text-2xl font-semibold tracking-tight">Follow every release</h2>
            </div>
            <Bell class="size-5 text-muted-foreground" />
          </div>
          <p class="mt-3 max-w-xl text-sm leading-6 text-muted-foreground">
            Follow a translation to get in-app updates when a new release lands. Your reading progress stays attached to the exact translation you chose.
          </p>
          <Button class="mt-6" variant="outline">
            Build your library
            <ChevronRight class="size-4" />
          </Button>
        </div>

        <div class="rounded-2xl bg-amber-50 p-6 text-amber-950 sm:p-8">
          <div class="flex items-center gap-2 text-sm font-semibold">
            <BookOpen class="size-4" />
            Reader-first design
          </div>
          <p class="mt-4 text-2xl font-semibold leading-tight tracking-tight">Pick up where the story left you.</p>
          <p class="mt-3 text-sm leading-6 text-amber-900/70">Progress, bookmarks, and notifications belong to your Reader account.</p>
        </div>
      </section>

      <footer class="mt-12 flex flex-col justify-between gap-3 border-t border-border pt-5 text-xs text-muted-foreground sm:flex-row sm:items-center">
        <p>Novel Platform · A calm home for ongoing stories.</p>
        <p class="inline-flex items-center gap-2">
          <span class="size-1.5 rounded-full" :class="apiStatus === 'online' ? 'bg-emerald-500' : apiStatus === 'offline' ? 'bg-rose-500' : 'bg-amber-500'" />
          {{ apiStatusLabel }}
        </p>
      </footer>
    </main>
  </div>
</template>
