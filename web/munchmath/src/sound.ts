class SoundFX {
  private ctx: AudioContext | null = null;
  enabled = true;

  private getCtx(): AudioContext | null {
    if (!this.enabled || typeof window === "undefined") return null;
    if (!this.ctx) {
      const AC = window.AudioContext || (window as unknown as { webkitAudioContext: typeof AudioContext }).webkitAudioContext;
      if (AC) this.ctx = new AC();
    }
    if (this.ctx?.state === "suspended") this.ctx.resume().catch(() => {});
    return this.ctx;
  }

  private tone(freq: number, dur: number, type: OscillatorType = "triangle", gainVal = 0.14, delay = 0) {
    const ctx = this.getCtx();
    if (!ctx) return;
    const now = ctx.currentTime + delay;
    const osc = ctx.createOscillator();
    const gain = ctx.createGain();
    osc.type = type;
    osc.frequency.setValueAtTime(freq, now);
    gain.gain.setValueAtTime(gainVal, now);
    gain.gain.exponentialRampToValueAtTime(0.001, now + dur);
    osc.connect(gain);
    gain.connect(ctx.destination);
    osc.start(now);
    osc.stop(now + dur);
  }

  snap() {
    this.tone(420, 0.08, "triangle", 0.14);
    this.tone(560, 0.08, "sine", 0.1, 0.04);
  }

  gateOpen() {
    this.tone(330, 0.12, "triangle", 0.15, 0);
    this.tone(494, 0.14, "triangle", 0.15, 0.08);
    this.tone(659, 0.22, "sine", 0.16, 0.16);
  }

  bonk() {
    this.tone(140, 0.14, "sawtooth", 0.1);
  }

  win() {
    [523, 659, 784, 1046].forEach((f, i) => this.tone(f, 0.2, "triangle", 0.15, i * 0.08));
  }
}

export const sfx = new SoundFX();
