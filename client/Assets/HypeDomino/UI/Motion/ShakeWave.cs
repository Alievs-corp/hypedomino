using HypeDomino.UI.Tokens;
using UnityEngine;

namespace HypeDomino.UI.Motion
{
    public readonly struct ShakeWave
    {
        const float RadiansPerCycle = Mathf.PI * 2f;
        const float MillisecondsPerSecond = 1000f;

        public readonly Vector2 Direction;
        public readonly float Amplitude;
        public readonly float StartMs;
        public readonly float DurationMs;

        public ShakeWave(Vector2 direction, float amplitude, float startMs, float durationMs)
        {
            Direction = direction;
            Amplitude = amplitude;
            StartMs = startMs;
            DurationMs = durationMs;
        }

        public static ShakeWave Of(in ScoreBurst burst, Vector2 direction, float startMs) =>
            new ShakeWave(direction, burst.ShakeAmplitude, startMs, burst.ShakeDurationMs);

        public bool Moves => Amplitude > 0f && DurationMs > 0f;

        public float EndMs => StartMs + DurationMs;

        public static Vector2 DirectionAt(float turns) =>
            new Vector2(Mathf.Cos(turns * RadiansPerCycle), Mathf.Sin(turns * RadiansPerCycle));

        public Vector2 OffsetAt(float nowMs)
        {
            var elapsedMs = nowMs - StartMs;
            if (!Moves || elapsedMs <= 0f || elapsedMs >= DurationMs) return Vector2.zero;
            var reach = Amplitude * (1f - elapsedMs / DurationMs);
            var swing = Mathf.Sin(RadiansPerCycle * TokenMotion.ShakeFrequencyHz * elapsedMs / MillisecondsPerSecond);
            return Direction * (reach * swing);
        }
    }
}
