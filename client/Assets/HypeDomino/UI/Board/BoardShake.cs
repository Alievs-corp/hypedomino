using HypeDomino.UI.Effects;
using HypeDomino.UI.Motion;
using UnityEngine;

namespace HypeDomino.UI.Board
{
    public sealed class BoardShake : MonoBehaviour, IEffectSettingsTarget
    {
        public const uint DefaultSeed = 2463534242u;

        const float UnitRange = 16777216f;
        const uint UnitMask = 0xFFFFFFu;
        const float MillisecondsPerSecond = 1000f;

        uint random = DefaultSeed;
        ShakeWave wave;
        Vector3 rest;
        EffectLevel level = EffectLevel.Medium;
        bool reduceMotion;

        public bool IsShaking { get; private set; }

        public ShakeWave Wave => wave;

        public Vector3 Rest => rest;

        public void Seed(uint seed) => random = seed != 0 ? seed : DefaultSeed;

        public void Configure(EffectLevel effectLevel, bool reduce)
        {
            if (effectLevel != level || reduce) Land();
            level = effectLevel;
            reduceMotion = reduce;
        }

        public void Shake(int step, float startMs)
        {
            var burst = ScoreCascade.Burst(step, level, reduceMotion);
            if (burst.ShakeAmplitude <= 0 || burst.ShakeDurationMs <= 0) return;
            if (!IsShaking) rest = transform.localPosition;
            wave = ShakeWave.Of(in burst, ShakeWave.DirectionAt(NextUnit()), startMs);
            IsShaking = true;
        }

        public void Land()
        {
            if (!IsShaking) return;
            IsShaking = false;
            transform.localPosition = rest;
        }

        public void Tick(float nowMs)
        {
            if (!IsShaking) return;
            if (nowMs >= wave.EndMs)
            {
                Land();
                return;
            }
            transform.localPosition = rest + (Vector3)wave.OffsetAt(nowMs);
        }

        float NextUnit()
        {
            random ^= random << 13;
            random ^= random >> 17;
            random ^= random << 5;
            return (random & UnitMask) / UnitRange;
        }

        void Update() => Tick(Time.unscaledTime * MillisecondsPerSecond);

        void OnDisable() => Land();
    }
}
