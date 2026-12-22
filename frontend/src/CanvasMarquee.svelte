<script lang="ts">
  import type { Rect } from './canvasSelection';

  let { rect }: { rect: Rect } = $props();
</script>

<div class="canvas-marquee" aria-hidden="true"
  style:left={`${rect.x}px`} style:top={`${rect.y}px`} style:width={`${rect.width}px`} style:height={`${rect.height}px`}></div>

<style>
  .canvas-marquee {
    position: absolute;
    z-index: 3;
    box-sizing: border-box;
    border: 1px solid var(--accent);
    background: color-mix(in srgb, var(--accent) 15%, transparent);
    pointer-events: none;
  }
</style>
