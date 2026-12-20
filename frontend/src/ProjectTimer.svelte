<script lang="ts">
  import { onDestroy } from 'svelte';
  import Pause from '@lucide/svelte/icons/pause';
  import Play from '@lucide/svelte/icons/play';
  import Square from '@lucide/svelte/icons/square';
  import X from '@lucide/svelte/icons/x';
  import CheckboxField from './CheckboxField.svelte';
  import { m } from './paraglide/messages.js';

  let { onRestoreFocus }: { onRestoreFocus: () => void } = $props();

  const minute = 60_000;
  const maxMinutes = 24 * 60;
  let lastMinutes = 25;
  let lastNotifyOnEnd = false;
  let minutes = $state<number | null>(lastMinutes);
  let notifyOnEnd = $state(false);
  let badInput = $state(false);
  let durationError = $derived.by(() => {
    if (badInput) return m.timer_duration_integer();
    if (minutes == null) return m.timer_duration_required();
    if (minutes < 1) return m.timer_duration_minimum();
    if (minutes > maxMinutes) return m.timer_duration_maximum({ max: maxMinutes });
    if (!Number.isInteger(minutes)) return m.timer_duration_integer();
    return '';
  });
  let draftDuration = $derived(!durationError && minutes != null ? minutes * minute : 0);
  let duration = $state(0);
  let remaining = $state(0);
  let deadline = $state<number>();
  let running = $derived(deadline !== undefined);
  let finished = $derived(duration > 0 && remaining === 0);
  let progress = $derived(duration > 0 ? 1 - remaining / duration : 0);
  let showHours = $derived(duration >= 60 * minute);
  let remainingSeconds = $derived(Math.ceil(remaining / 1000));
  let elapsedTime = $derived(formatTime(duration / 1000 - remainingSeconds, showHours));
  let remainingTime = $derived(formatTime(remainingSeconds, showHours));

  let dialog: HTMLDialogElement;
  let bar: HTMLDivElement;
  let pauseButton = $state<HTMLButtonElement>();
  let stopButton = $state<HTMLButtonElement>();
  let bell: { context: AudioContext; buffer: Promise<AudioBuffer | undefined> } | undefined;

  onDestroy(stopBell);

  function formatTime(totalSeconds: number, showHours: boolean) {
    const hours = String(Math.floor(totalSeconds / 3600)).padStart(2, '0');
    const minutes = String(Math.floor(totalSeconds / 60) % 60).padStart(2, '0');
    const seconds = String(totalSeconds % 60).padStart(2, '0');
    return showHours ? `${hours}:${minutes}:${seconds}` : `${minutes}:${seconds}`;
  }

  export function open() {
    minutes = lastMinutes;
    notifyOnEnd = lastNotifyOnEnd;
    badInput = false;
    dialog.showModal();
  }

  export function isOpen() {
    return dialog.open;
  }

  function start(event: SubmitEvent) {
    event.preventDefault();
    if (!draftDuration) return;
    stopBell();
    lastNotifyOnEnd = notifyOnEnd;
    if (notifyOnEnd) prepareBell();
    lastMinutes = draftDuration / minute;
    duration = remaining = draftDuration;
    deadline = Date.now() + duration;
    dialog.close();
  }

  function prepareBell() {
    try {
      // Enable audio during the user's Start action so it can play at the deadline.
      const context = new AudioContext();
      const reportIfOpen = (error: unknown): undefined => { if (context.state !== 'closed') reportBellError(error); };
      void context.resume().catch(reportIfOpen);
      const buffer = fetch(`${import.meta.env.BASE_URL}audio/timer-bell.mp3`)
        .then((response) => {
          if (!response.ok) throw new Error(`HTTP ${response.status}`);
          return response.arrayBuffer();
        })
        .then((data) => context.state === 'closed' ? undefined : context.decodeAudioData(data))
        .catch(reportIfOpen);
      bell = { context, buffer };
    } catch (error) {
      reportBellError(error);
    }
  }

  async function playBell() {
    const sound = bell;
    if (!sound) return;
    const buffer = await sound.buffer;
    if (bell !== sound) return;
    if (!buffer) {
      stopBell();
      return;
    }

    const source = sound.context.createBufferSource();
    source.buffer = buffer;
    source.connect(sound.context.destination);
    source.onended = () => { if (bell === sound) stopBell(); };
    source.start();
  }

  function stopBell() {
    const sound = bell;
    bell = undefined;
    if (sound) void sound.context.close().catch(reportBellError);
  }

  function reportBellError(error: unknown) {
    console.error(m.timer_bell_failed(), error);
  }

  function updateRemaining(end: number) {
    if (deadline !== end) return;
    remaining = Math.max(0, Math.min(duration, end - Date.now()));
    if (remaining === 0) {
      deadline = undefined;
      void playBell().catch(reportBellError);
      if (pauseButton === document.activeElement) stopButton?.focus({ preventScroll: true });
    }
  }

  $effect(() => {
    const end = deadline;
    if (end === undefined) return;

    const updateFrame = () => {
      updateRemaining(end);
      if (deadline === end) frame = requestAnimationFrame(updateFrame);
    };
    // Animation frames can pause while the window is hidden.
    const checkDeadline = () => {
      updateRemaining(end);
      if (deadline === end) timeout = setTimeout(checkDeadline, remaining);
    };

    let frame = requestAnimationFrame(updateFrame);
    let timeout = setTimeout(checkDeadline, Math.max(0, end - Date.now()));
    return () => {
      cancelAnimationFrame(frame);
      clearTimeout(timeout);
    };
  });

  function togglePause() {
    if (deadline === undefined) {
      deadline = Date.now() + remaining;
    } else {
      updateRemaining(deadline);
      deadline = undefined;
    }
  }

  function stop() {
    if (bar.contains(document.activeElement)) onRestoreFocus();
    stopBell();
    deadline = undefined;
    duration = remaining = 0;
  }
</script>

<div class="timer" bind:this={bar}>
  {#if duration > 0}
    {@const stopLabel = finished ? m.close() : m.timer_stop()}
    <div class="timer-track" class:paused={!running && !finished} role="progressbar" aria-label={m.writing_timer()}
      aria-valuenow={Math.floor(progress * 100)}
      aria-valuetext={finished ? m.timer_finished() : `${m.timer_elapsed()} ${elapsedTime}, ${m.timer_remaining()} ${remainingTime}`}
      title={finished ? m.timer_finished() : undefined}>
      <span class="timer-fill" style:--timer-progress={progress}></span>
    </div>
    <div class="timer-controls">
      <div class="timer-time">
        <span>{m.timer_elapsed()}</span>
        <strong>{elapsedTime}</strong>
      </div>
      <div class="timer-actions">
        {#if !finished}
          {@const label = running ? m.timer_pause() : m.timer_resume()}
          <button class="icon-button" type="button" bind:this={pauseButton} aria-label={label} title={label}
            onmousedown={(event) => event.preventDefault()} onclick={togglePause}>
            {#if running}<Pause size={17} aria-hidden="true" />{:else}<Play size={17} aria-hidden="true" />{/if}
          </button>
        {/if}
        <button class="icon-button" type="button" bind:this={stopButton} aria-label={stopLabel} title={stopLabel}
          onmousedown={(event) => event.preventDefault()} onclick={stop}>
          {#if finished}<X size={17} aria-hidden="true" />{:else}<Square size={16} aria-hidden="true" />{/if}
        </button>
      </div>
      <div class="timer-time">
        <span>{m.timer_remaining()}</span>
        <strong>{remainingTime}</strong>
      </div>
    </div>
  {/if}
  <span class="timer-status" role="status">{finished ? m.timer_finished() : ''}</span>
</div>

<dialog bind:this={dialog} aria-labelledby="timer-dialog-title">
  <form onsubmit={start} novalidate>
    <h2 id="timer-dialog-title">{m.writing_timer()}</h2>
    <div class="floating-field">
      <input class="floating-control" id="timer-minutes" type="number" placeholder=" " bind:value={minutes}
        inputmode="numeric" min="1" max={maxMinutes} step="1" required aria-invalid={!!durationError}
        aria-describedby={durationError ? 'timer-duration-error' : undefined}
        oninput={(event) => { badInput = event.currentTarget.validity.badInput; }} />
      <label class="floating-label" for="timer-minutes">{m.timer_duration()}</label>
    </div>
    <div id="timer-duration-error" aria-live="polite" aria-atomic="true">
      {#if durationError}<p class="error">{durationError}</p>{/if}
    </div>
    <CheckboxField label={m.timer_notify_on_end()} bind:checked={notifyOnEnd} />
    <div class="dialog-actions">
      <button class="secondary" type="button" onclick={() => dialog.close()}>{m.cancel()}</button>
      <button class="primary" type="submit" disabled={!draftDuration}>
        {duration > 0 && !finished ? m.timer_restart() : m.timer_start()}
      </button>
    </div>
  </form>
</dialog>

<style>
  #timer-minutes { appearance: textfield; }
  #timer-minutes::-webkit-inner-spin-button,
  #timer-minutes::-webkit-outer-spin-button { -webkit-appearance: none; margin: 0; }

  .timer {
    position: relative;
    z-index: 4;
    grid-area: 1 / 1 / 2 / -1;
  }
  .timer-track { height: 8px; overflow: hidden; background: var(--border); }
  .timer-fill {
    display: block;
    height: 100%;
    background: var(--accent);
    transform: scaleX(var(--timer-progress));
    transform-origin: left center;
  }
  .timer-track.paused .timer-fill { background: var(--border-hover); }
  .timer-controls {
    position: absolute;
    inset-block-start: 100%;
    inset-inline: 0;
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto minmax(0, 1fr);
    align-items: center;
    width: max-content;
    max-width: 100%;
    margin-inline: auto;
    border: 1px solid var(--border);
    border-top: 0;
    background: var(--surface);
    opacity: 0;
    pointer-events: none;
  }
  .timer:is(:hover, :focus-within) .timer-controls { opacity: 1; pointer-events: auto; }
  .timer-time { padding-inline: 12px; text-align: center; font-size: .75rem; overflow-wrap: anywhere; }
  .timer-time span { display: block; color: var(--muted); }
  .timer-time strong { font-size: .875rem; font-variant-numeric: tabular-nums; }
  .timer-actions { display: flex; }
  .timer-controls .icon-button { border: 0; color: var(--accent); background: transparent; }
  .timer-controls .icon-button:hover { background: var(--surface-hover); }
  .timer-controls .icon-button:focus-visible { outline-offset: -3px; }
  .timer-status { position: absolute; width: 1px; height: 1px; overflow: hidden; clip-path: inset(50%); white-space: nowrap; }

  @media (hover: none) {
    .timer-controls { opacity: 1; pointer-events: auto; }
  }
</style>
