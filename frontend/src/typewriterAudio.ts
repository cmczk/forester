export function createTypewriterAudio() {
  const context = new AudioContext();
  const volume = context.createGain();
  volume.gain.value = 0.25;
  volume.connect(context.destination);

  const load = new AbortController();
  const reportError = (error: unknown) => {
    if (!load.signal.aborted) console.warn('Could not play typewriter sound', error);
  };
  // Decode the bundled sample once so successive keystrokes can overlap.
  const sample = fetch(`${import.meta.env.BASE_URL}audio/typewriter-key.mp3`, { signal: load.signal })
    .then((response) => {
      if (!response.ok) throw new Error(`HTTP ${response.status}`);
      return response.arrayBuffer();
    })
    .then((bytes) => context.decodeAudioData(bytes))
    .catch(reportError);

  return {
    play() {
      const resume = context.state === 'running' ? undefined : context.resume();
      void Promise.all([sample, resume]).then(([buffer]) => {
        if (!buffer || load.signal.aborted) return;
        const key = context.createBufferSource();
        key.buffer = buffer;
        key.connect(volume);
        key.start();
      }).catch(reportError);
    },
    destroy() {
      load.abort();
      void context.close();
    },
  };
}
