using HypeDomino.UI.Effects;
using HypeDomino.UI.Motion;
using HypeDomino.UI.Tokens;
using UnityEngine;

namespace HypeDomino.UI.Board
{
    public sealed class BoardZoom : MonoBehaviour, IEffectSettingsTarget
    {
        Tween zoom;
        float shownScale;
        bool reduceMotion;

        public bool IsZooming { get; private set; }

        public void Configure(EffectLevel level, bool reduce)
        {
            reduceMotion = reduce;
            if (reduce) Land();
        }

        public void Show(float scale, float nowMs, bool snap)
        {
            if (snap || reduceMotion)
            {
                shownScale = scale;
                Land();
                return;
            }
            if (Mathf.Approximately(scale, shownScale)) return;
            var shownNow = shownScale * RatioAt(nowMs);
            shownScale = scale;
            if (shownNow <= 0f || scale <= 0f)
            {
                Land();
                return;
            }
            var from = shownNow / scale;
            zoom = new Tween(0, TweenChannel.Scale, new Vector3(from, from, 1f), Vector3.one, nowMs, TokenDurationMs.Slow, TokenEasing.Standard, false);
            IsZooming = true;
            Apply(zoom.From);
        }

        public void Tick(float nowMs)
        {
            if (!IsZooming) return;
            Apply(zoom.ValueAt(nowMs));
            if (nowMs >= zoom.EndMs) IsZooming = false;
        }

        public void Land()
        {
            IsZooming = false;
            Apply(Vector3.one);
        }

        float RatioAt(float nowMs) => IsZooming ? zoom.ValueAt(nowMs).x : 1f;

        void Apply(Vector3 scale)
        {
            if (transform.localScale != scale) transform.localScale = scale;
        }

        void Update() => Tick(Time.unscaledTime * 1000f);
    }
}
