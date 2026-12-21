class SoundFX {
  private ctx: AudioContext | null = null;
  enabled = true;

  private getCtx(): AudioContext | null {
    if (!this.enabled || typeof window === "undefined") return null;
    if (!this.ctx) {
      const AC = window.AudioContext || (window as unknown as { webkitAudioContext: typeof AudioContext }).webkitAudioContext;
      if (AC) this.ctx = new AC();
    }
    if (this.ctx?.state === "suspended") {
      this.ctx.resume().catch(() => {});
    }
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

  hit(multiplier = 1) {
    const base = 360 + multiplier * 65;
    this.tone(base, 0.11, "triangle", 0.16, 0);
    this.tone(base * 1.35, 0.14, "sine", 0.14, 0.06);
  }

  miss() {
    this.tone(170, 0.18, "sawtooth", 0.12, 0);
    this.tone(120, 0.24, "sawtooth", 0.12, 0.1);
  }

  victory() {
    [523, 659, 784, 1046].forEach((f, i) => this.tone(f, 0.2, "triangle", 0.15, i * 0.09));
  }

  defeat() {
    [330, 294, 247, 196].forEach((f, i) => this.tone(f, 0.22, "sawtooth", 0.1, i * 0.11));
  }
}

export const sfx = new SoundFX();
