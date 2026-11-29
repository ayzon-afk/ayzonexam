<script lang="ts">
  import type { SlangItem } from '../../lib/api'
  import { t, type Key } from '../../lib/i18n/index.svelte'

  // Метки фразы: сленг или разговорное, уровень и «можно на Speaking».
  let { p }: { p: SlangItem } = $props()
</script>

<span class="badges">
  <span class="b" class:slang={p.kind === 'slang'}>{t(`slang.kind.${p.kind}` as Key)}</span>
  <span class="b">{p.level}</span>
  {#if p.speaking}<span class="b ok">🎤 {t('slang.speakingOk')}</span>{/if}
</span>

<style>
  .badges {
    display: flex;
    flex-wrap: wrap;
    gap: 4px;
  }

  .b {
    padding: 1px 8px;
    border-radius: 9px;
    background: var(--surface);
    color: var(--hint);
    font-size: 12px;
    font-weight: 600;
    white-space: nowrap;
  }

  .slang {
    background: color-mix(in srgb, #8e44ad 14%, transparent);
    color: #8e44ad;
  }

  .ok {
    background: color-mix(in srgb, var(--ok) 14%, transparent);
    color: var(--ok);
  }
</style>
