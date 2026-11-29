using HypeDomino.UI.Board;
using HypeDomino.UI.Motion;
using HypeDomino.UI.Tokens;
using NUnit.Framework;
using UnityEngine;

namespace HypeDomino.Tests.PlayMode
{
    public sealed class BoardZoomTests
    {
        const float Tolerance = 1e-4f;

        GameObject board;
        BoardZoom zoom;

        float Shown => board.transform.localScale.x;

        [SetUp]
        public void Build()
        {
            board = new GameObject("Board", typeof(RectTransform));
            zoom = board.AddComponent<BoardZoom>();
        }

        [TearDown]
        public void Destroy() => Object.DestroyImmediate(board);

        static float Expected(float from, float elapsedMs) =>
            Mathf.LerpUnclamped(from, 1f, Easing.Evaluate(TokenEasing.Standard, elapsedMs / TokenDurationMs.Slow));

        [Test]
        public void TheFirstScaleShowsAtOnce()
        {
            zoom.Show(100f, 0f, false);

            Assert.AreEqual(1f, Shown);
            Assert.IsFalse(zoom.IsZooming);
        }

        [Test]
        public void ARescaleZoomsFromTheOldSizeInSlowWithStandard()
        {
            zoom.Show(100f, 0f, false);

            zoom.Show(50f, 1000f, false);
            Assert.IsTrue(zoom.IsZooming);
            Assert.AreEqual(2f, Shown, Tolerance);
            Assert.AreEqual(Vector3.one.z, board.transform.localScale.z);

            zoom.Tick(1000f + TokenDurationMs.Slow / 2f);
            Assert.AreEqual(Expected(2f, TokenDurationMs.Slow / 2f), Shown, Tolerance);
            Assert.Greater(Shown, 1f);
            Assert.Less(Shown, 2f);

            zoom.Tick(1000f + TokenDurationMs.Slow);
            Assert.AreEqual(1f, Shown);
            Assert.IsFalse(zoom.IsZooming);
        }

        [Test]
        public void AGrowingChainZoomsInFromTheSmallerSize()
        {
            zoom.Show(50f, 0f, false);

            zoom.Show(100f, 0f, false);

            Assert.AreEqual(0.5f, Shown, Tolerance);
            zoom.Tick(TokenDurationMs.Slow);
            Assert.AreEqual(1f, Shown);
        }

        [Test]
        public void ARescaleDuringAZoomStartsFromTheSizeShown()
        {
            zoom.Show(100f, 0f, false);
            zoom.Show(50f, 0f, false);
            zoom.Tick(TokenDurationMs.Slow / 2f);
            var shownSize = 50f * Shown;

            zoom.Show(25f, TokenDurationMs.Slow / 2f, false);

            Assert.AreEqual(shownSize / 25f, Shown, Tolerance);
            zoom.Tick(TokenDurationMs.Slow);
            Assert.Greater(Shown, 1f, "the new zoom runs its own slow duration");
            zoom.Tick(TokenDurationMs.Slow * 1.5f);
            Assert.AreEqual(1f, Shown);
        }

        [Test]
        public void TheSameScaleAgainKeepsTheZoomRunning()
        {
            zoom.Show(100f, 0f, false);
            zoom.Show(50f, 0f, false);

            zoom.Show(50f, 100f, false);
            zoom.Tick(100f);

            Assert.IsTrue(zoom.IsZooming);
            Assert.AreEqual(Expected(2f, 100f), Shown, Tolerance);
        }

        [Test]
        public void ASnapTakesTheNewScaleAtOnce()
        {
            zoom.Show(100f, 0f, false);
            zoom.Show(50f, 0f, false);

            zoom.Show(25f, 10f, true);

            Assert.AreEqual(1f, Shown);
            Assert.IsFalse(zoom.IsZooming);
            zoom.Show(25f, 20f, false);
            Assert.IsFalse(zoom.IsZooming);
        }

        [Test]
        public void ReduceMotionTakesTheNewScaleAtOnce()
        {
            zoom.Configure(EffectLevel.Medium, true);
            zoom.Show(100f, 0f, false);

            zoom.Show(50f, 0f, false);

            Assert.AreEqual(1f, Shown);
            Assert.IsFalse(zoom.IsZooming);
        }

        [Test]
        public void TurningReduceMotionOnLandsARunningZoom()
        {
            zoom.Show(100f, 0f, false);
            zoom.Show(50f, 0f, false);

            zoom.Configure(EffectLevel.Medium, true);

            Assert.AreEqual(1f, Shown);
            Assert.IsFalse(zoom.IsZooming);
        }

        [Test]
        public void AnEmptiedBoardTakesNoZoom()
        {
            zoom.Show(100f, 0f, false);

            zoom.Show(0f, 0f, false);
            Assert.IsFalse(zoom.IsZooming);
            zoom.Show(100f, 10f, false);
            Assert.IsFalse(zoom.IsZooming);
            Assert.AreEqual(1f, Shown);
        }

        [Test]
        public void AShakeDuringAZoomSwingsAroundTheSameRestAndTheZoomKeepsItsScale()
        {
            var rest = new Vector3(40f, -20f, 0f);
            board.transform.localPosition = rest;
            var shake = board.AddComponent<BoardShake>();
            shake.Seed(7u);
            zoom.Show(100f, 0f, false);
            zoom.Show(50f, 0f, false);

            shake.Shake(4, 0f);
            zoom.Tick(10f);
            shake.Tick(10f);

            Assert.IsTrue(shake.IsShaking);
            Assert.AreEqual(rest, shake.Rest);
            Assert.AreNotEqual(rest, board.transform.localPosition);
            Assert.AreEqual(Expected(2f, 10f), Shown, Tolerance);

            zoom.Tick(TokenDurationMs.Slow);
            shake.Tick(TokenDurationMs.Slow);

            Assert.AreEqual(rest, board.transform.localPosition);
            Assert.AreEqual(Vector3.one, board.transform.localScale);
        }

        [Test]
        public void ZoomingAllocatesNothing()
        {
            var nowMs = 0f;
            var scale = 100f;
            TestDelegate frame = () =>
            {
                scale = scale > 60f ? 50f : 100f;
                zoom.Show(scale, nowMs, false);
                zoom.Tick(nowMs += 10f);
                zoom.Tick(nowMs += 10f);
            };
            zoom.Show(scale, nowMs, false);
            frame();

            Assert.That(frame, Allocates.Nothing);
            Assert.IsTrue(zoom.IsZooming);
        }
    }
}
