import { api } from './api'

// Произношение фразы «Как говорят американцы»: запись американским голосом с сервера (озвучивается один раз и
// хранится); сервер не смог — голос телефона (en-US), если он есть.
let playing: HTMLAudioElement | null = null

export async function sayPhrase(id: number, text: string): Promise<void> {
  playing?.pause()
  try {
    const { url } = await api.slangAudio(id)
    playing = new Audio(url)
    await playing.play()
  } catch {
    speakLocally(text)
  }
}

function speakLocally(text: string) {
  if (!('speechSynthesis' in window)) return
  const u = new SpeechSynthesisUtterance(text)
  u.lang = 'en-US'
  u.voice = speechSynthesis.getVoices().find((v) => v.lang === 'en-US') ?? null
  speechSynthesis.cancel()
  speechSynthesis.speak(u)
}
