<script lang="ts">
  import { onMount, type Component } from 'svelte'
  import Skeleton from '../components/Skeleton.svelte'
  import TabBar from '../components/TabBar.svelte'
  import Home from '../tabs/Home.svelte'
  import Exams from '../tabs/Exams.svelte'
  import Rating from '../tabs/Rating.svelte'
  import Community from '../tabs/Community.svelte'
  import Profile from '../tabs/Profile.svelte'
  import WritingNew from './writing/New.svelte'
  import WritingResult from './writing/Result.svelte'
  import type { Me } from '../lib/api'
  import { t } from '../lib/i18n/index.svelte'
  import { back, current, nav, replace } from '../lib/nav.svelte'

  let { me, onchange, onlogout }: { me: Me; onchange: (me: Me) => void; onlogout: () => void } = $props()

  type Lazy = () => Promise<{ default: Component<any> }>

  // Экраны поверх вкладок грузятся при первом открытии: телефон не качает то, куда ученик не заходил.
  const screens: Record<string, Lazy> = {
    news: () => import('./news/News.svelte'),
    post: () => import('./news/Post.svelte'),
    tournament: () => import('./Tournament.svelte'),
    center: () => import('./center/Center.svelte'),
    centers: () => import('./center/Centers.svelte'),
    apply: () => import('./center/Apply.svelte'),
    centerRequests: () => import('./cabinet/Cabinet.svelte'),
    cabinet: () => import('./cabinet/Cabinet.svelte'),
    practice: () => import('./exam/Practice.svelte'),
    test: () => import('./exam/Test.svelte'),
    attempt: () => import('./exam/Attempt.svelte'),
    level: () => import('./exam/Level.svelte'),
    speaking: () => import('./speaking/Speaking.svelte'),
    speakingCheck: () => import('./speaking/Result.svelte'),
    drill: () => import('./drill/Drill.svelte'),
    slang: () => import('./slang/Slang.svelte'),
    slangCard: () => import('./slang/Card.svelte'),
    mock: () => import('./mock/Mock.svelte'),
    mockWriting: () => import('./mock/Writing.svelte'),
    mockSpeaking: () => import('./mock/Speaking.svelte'),
    report: () => import('./mock/Report.svelte'),
    duel: () => import('./social/Duel.svelte'),
    friends: () => import('./social/Friends.svelte'),
    teacher: () => import('./demo/Teacher.svelte'),
    review: () => import('./demo/Review.svelte'),
    group: () => import('./demo/Group.svelte'),
    premium: () => import('./Premium.svelte'),
    history: () => import('./History.svelte'),
    support: () => import('./Support.svelte'),
    admin: () => import('./admin/Admin.svelte'),
  }

  // Загруженные экраны — сразу из памяти: переход не показывает заготовку и идёт плавно.
  const loaded = $state<Record<string, Component<any>>>({})
  function load(s: string) {
    return screens[s]!().then((m) => (loaded[s] = m.default))
  }

  // Через пару секунд после открытия — подгрузить экраны заранее: первый экран не ждёт их, а переходы
  // потом мгновенные. Админку и кабинет центра ученики не качают. Неудача не страшна — экран загрузится при нажатии.
  const staffOnly: Record<string, () => boolean> = {
    admin: () => me.admin,
    cabinet: () => !!me.center?.role,
    centerRequests: () => !!me.center?.role,
  }
  onMount(() => {
    const id = setTimeout(() => Object.keys(screens).forEach((s) => (staffOnly[s]?.() ?? true) && load(s).catch(() => {})), 2000)
    return () => clearTimeout(id)
  })

  const top = $derived(current())

  // Кабинет центра и админка на широком экране (компьютер, Telegram во весь экран) — как на сайте:
  // разделы слева, во всю ширину, без вкладок ученика (DECISIONS 2026-11-25).
  // Свой matchMedia, а не MediaQuery из svelte/reactivity: тот добавлял к первому экрану 3 КБ.
  const mq = matchMedia('(min-width: 900px)')
  let wide = $state(mq.matches)
  onMount(() => {
    const on = () => (wide = mq.matches)
    mq.addEventListener('change', on)
    return () => mq.removeEventListener('change', on)
  })
  const site = $derived(wide && top && ['cabinet', 'centerRequests', 'admin'].includes(top.s) ? top.s : null)
  const cabRoute = $derived(top?.s === 'cabinet' || top?.s === 'centerRequests' ? top : null)
</script>

{#if site === 'admin'}
  {#await import('./admin/AdminSite.svelte')}
    <main><Skeleton rows={6} /></main>
  {:then m}
    <m.default name={me.first_name || me.nickname} onexit={back} />
  {:catch}
    <main><p class="error">{t('app.error')}</p></main>
  {/await}
{:else if site}
  {#await import('./cabinet/CabinetSite.svelte')}
    <main><Skeleton rows={6} /></main>
  {:then m}
    <m.default
      {me}
      onexit={back}
      start={cabRoute?.section ?? (site === 'centerRequests' ? 'requests' : 'overview')}
      onsection={(id: string) => cabRoute && (cabRoute.section = id)}
    />
  {:catch}
    <main><p class="error">{t('app.error')}</p></main>
  {/await}
{:else}
  <div class="shell">
    <main class:sub={!!top}>
      {#if !top}
        {#if nav.tab === 'home'}
          <Home {me} />
        {:else if nav.tab === 'exams'}
          <Exams />
        {:else if nav.tab === 'rating'}
          <Rating {me} {onchange} />
        {:else if nav.tab === 'community'}
          <Community />
        {:else}
          <Profile {me} {onchange} {onlogout} />
        {/if}
      {:else if top.s === 'writingNew'}
        <WritingNew onback={back} oncreated={(id) => replace({ s: 'writingCheck', id })} />
      {:else if top.s === 'writingCheck'}
        {#key top.id}
          <WritingResult id={top.id} onback={back} onagain={() => replace({ s: 'writingNew' })} />
        {/key}
      {:else if loaded[top.s]}
        {@const Screen = loaded[top.s]}
        {#key top}
          <Screen r={top} {me} {onchange} />
        {/key}
      {:else}
        {#await load(top.s)}
          <Skeleton rows={4} />
        {:catch}
          <p class="error">{t('app.error')}</p>
          <button class="btn btn-plain" onclick={back}>{t('onb.back')}</button>
        {/await}
      {/if}
    </main>

    <TabBar sub={!!top} />
  </div>
{/if}

<style>
  main {
    min-height: 100vh;
    max-width: 720px;
    margin: 0 auto;
    padding: calc(var(--safe-top) + 16px) 16px calc(var(--tabbar-h) + var(--safe-bottom) + 16px);
    display: flex;
    flex-direction: column;
    gap: 12px;
  }

  .sub {
    padding-bottom: calc(var(--safe-bottom) + 24px);
  }

  @media (min-width: 900px) {
    .shell {
      padding-left: var(--side-w);
    }

    main,
    .sub {
      padding: calc(var(--safe-top) + 32px) 24px 48px;
    }
  }
</style>
