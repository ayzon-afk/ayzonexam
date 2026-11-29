<script lang="ts">
  import { onMount } from 'svelte'
  import { api, type SlangItem } from '../lib/api'
  import { t } from '../lib/i18n/index.svelte'
  import { go } from '../lib/nav.svelte'

  // Главная: «Слово дня» из раздела «Как говорят американцы» и вход в раздел.
  let word = $state<SlangItem | null>(null)

  onMount(() => {
    api.slangWord().then((w) => (word = w), () => {})
  })
</script>

{#if word}
  <div class="card word">
    <button class="main" onclick={() => go({ s: 'slangCard', id: word!.id })}>
      <span class="tag">💬 {t('slang.word')}</span>
      <strong>{word.phrase}</strong>
      <span class="hint">{word.meaning}</span>
    </button>
    <button class="more" onclick={() => go({ s: 'slang' })}>{t('slang.title')} ›</button>
  </div>
{/if}

<style>
  .word {
    display: grid;
    gap: 8px;
  }

  .main {
    display: grid;
    gap: 2px;
    text-align: left;
    overflow-wrap: anywhere;
  }

  strong {
    font-size: 20px;
  }

  .more {
    justify-self: start;
    text-align: left;
  }
</style>
