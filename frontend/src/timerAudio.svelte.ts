import { ProjectService } from '../bindings/changeme/internal/desktop';
import { m } from './paraglide/messages.js';

const rain = 'rain';
const maxAudioBytes = 32 * 1024 * 1024;

export function createTimerAudio(projectPath: () => string) {
  let files = $state<string[]>([]);
  let choice = $state('');
  let busy = $state(false);
  let error = $state('');
  let listed = false;
  let destroyed = false;
  let draftSource = '';
  let playingSource = '';
  let media = $state<HTMLAudioElement>();
  let playing = $state(false);
  let volume = $state(100);
  let position = $state(0);
  let length = $state(0);
  let playbackError = $state('');

  function releaseURL(url: string) {
    if (url.startsWith('blob:')) URL.revokeObjectURL(url);
  }

  function releaseMedia(audio: HTMLAudioElement) {
    audio.pause();
    audio.removeAttribute('src');
    audio.load();
  }

  function clearDraft() {
    releaseURL(draftSource);
    draftSource = '';
    choice = '';
    error = '';
  }

  async function open() {
    clearDraft();
    if (listed) return;
    listed = true;
    try {
      const saved = await ProjectService.TimerAudioFiles(projectPath());
      if (!destroyed) files = [...new Set([...(saved ?? []), ...files])];
    } catch (reason) {
      listed = false;
      if (!destroyed) error = m.timer_audio_load_failed({ error: errorMessage(reason) });
    }
  }

  function errorMessage(reason: unknown) {
    return reason instanceof Error ? reason.message : String(reason);
  }

  async function select(value: string) {
    clearDraft();
    if (!value) return;

    busy = true;
    try {
      const source = value === rain
        ? `${import.meta.env.BASE_URL}audio/rain.mp3`
        : await ProjectService.TimerAudioSource(projectPath(), value);
      // WebKitGTK cannot reliably play media directly from Wails' custom URL scheme.
      const response = await fetch(source);
      if (!response.ok) throw new Error(`HTTP ${response.status}`);
      const blob = await response.blob();
      if (destroyed) return;
      draftSource = URL.createObjectURL(blob);
      choice = value;
    } catch (reason) {
      if (!destroyed) error = m.timer_audio_load_failed({ error: errorMessage(reason) });
    } finally {
      busy = false;
    }
  }

  async function readAudio(file: File) {
    if (file.size > maxAudioBytes) throw new Error(m.native_timer_audio_too_large());
    const url = URL.createObjectURL(file);
    const audio = new Audio();
    try {
      await new Promise<void>((resolve, reject) => {
        audio.preload = 'metadata';
        audio.onloadedmetadata = () => resolve();
        audio.onerror = () => reject(new Error(m.native_timer_audio_unsupported()));
        audio.src = url;
      });
      return await new Promise<string>((resolve, reject) => {
        const reader = new FileReader();
        reader.onload = () => resolve(String(reader.result).split(',', 2)[1] ?? '');
        reader.onerror = reader.onabort = () => reject(new Error(m.native_timer_audio_unreadable()));
        reader.readAsDataURL(file);
      });
    } finally {
      releaseMedia(audio);
      URL.revokeObjectURL(url);
    }
  }

  async function importFile(event: Event & { currentTarget: HTMLInputElement }) {
    const input = event.currentTarget;
    const file = input.files?.[0];
    input.value = '';
    if (!file || busy) return;
    busy = true;
    error = '';
    try {
      const encoded = await readAudio(file);
      if (destroyed) return;
      const name = await ProjectService.ImportTimerAudio(projectPath(), file.name, encoded);
      if (destroyed) return;
      files = [...files, name];
      await select(name);
    } catch (reason) {
      if (!destroyed) error = m.timer_audio_import_failed({ error: errorMessage(reason) });
    } finally {
      busy = false;
    }
  }

  function play() {
    const audio = media;
    if (!audio || !playing) return;
    playbackError = '';
    void audio.play().catch((reason) => {
      if (media !== audio || !playing || (reason instanceof DOMException && reason.name === 'AbortError')) return;
      playing = false;
      playbackError = m.timer_audio_play_failed({ error: errorMessage(reason) });
    });
  }

  function start() {
    stop();
    if (!draftSource) return;
    playingSource = draftSource;
    draftSource = '';
    const audio = new Audio();
    audio.loop = true;
    audio.volume = volume / 100;
    audio.ontimeupdate = () => { if (media === audio) position = audio.currentTime; };
    audio.ondurationchange = () => {
      if (media === audio) length = Number.isFinite(audio.duration) ? audio.duration : 0;
    };
    audio.onerror = () => {
      if (media !== audio) return;
      playing = false;
      playbackError = m.timer_audio_play_failed({ error: audio.error?.message || m.native_timer_audio_unsupported() });
    };
    media = audio;
    audio.src = playingSource;
    playing = true;
    play();
  }

  function pause() { media?.pause(); }

  function toggle() {
    if (playing) {
      playing = false;
      pause();
    } else {
      playing = true;
      play();
    }
  }

  function setVolume(percent: number) {
    volume = percent;
    if (media) media.volume = percent / 100;
  }

  function seek(seconds: number) {
    if (!media || !length) return;
    media.currentTime = position = seconds;
  }

  function stop() {
    const audio = media;
    media = undefined;
    playing = false;
    position = length = 0;
    playbackError = '';
    if (audio) releaseMedia(audio);
    releaseURL(playingSource);
    playingSource = '';
  }

  function destroy() {
    destroyed = true;
    clearDraft();
    stop();
  }

  return {
    get items() {
      return [{ value: '', label: m.timer_audio_none() }, { value: rain, label: m.timer_audio_rain() },
        ...files.map((name) => ({ value: name, label: name }))];
    },
    get choice() { return choice; },
    get busy() { return busy; },
    get error() { return error; },
    get hasPlayer() { return !!media; },
    get playing() { return playing; },
    get volume() { return volume; },
    get position() { return position; },
    get length() { return length; },
    get playbackError() { return playbackError; },
    open, clearDraft, select, importFile, start, pause, resume: play, toggle, seek, setVolume, stop, destroy,
  };
}
