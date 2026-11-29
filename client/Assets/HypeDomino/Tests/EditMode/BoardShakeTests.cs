using HypeDomino.UI.Board;
using HypeDomino.UI.Motion;
using HypeDomino.UI.Tokens;
using NUnit.Framework;
using UnityEngine;

namespace HypeDomino.Tests.EditMode
{
    public sealed class BoardShakeTests
    {
        const float StartMs = 100f;
        const float Tolerance = 1e-3f;
        const float QuarterSwingMs = 1000f / TokenMotion.ShakeFrequencyHz / 4f;

        static readonly Vector3 RestPosition = new Vector3(40f, -20f, 0f);

        GameObject root;
        GameObject hand;
        BoardShake shake;

        [SetUp]
        public void BuildBoard()
        {
            root = new GameObject("Match");
            var board = new GameObject("Board");
            board.transform.SetParent(root.transform, false);
            board.transform.localPosition = RestPosition;
            hand = new GameObject("Hand");
            hand.transform.SetParent(root.transform, false);
            shake = board.AddComponent<BoardShake>();
            shake.Seed(7u);
        }

        [TearDown]
        public void DestroyBoard() => Object.DestroyImmediate(root);

        Vector3 Board => shake.transform.localPosition;

        Vector2 Offset => Board - RestPosition;

        [Test]
        public void TheShakeSwingsAtTheTokenFrequency()
        {
            Assert.AreEqual(25, TokenMotion.ShakeFrequencyHz);
            Assert.AreEqual(10f, QuarterSwingMs, Tolerance);
        }

        [TestCase(1)]
        [TestCase(2)]
        [TestCase(3)]
        public void StepsWithoutAShakeLeaveTheBoardStill(int step)
        {
            shake.Shake(step, StartMs);
            shake.Tick(StartMs + QuarterSwingMs);

            Assert.IsFalse(shake.IsShaking);
            Assert.AreEqual(RestPosition, Board);
        }

        [TestCase(4, 6f, 180f)]
        [TestCase(5, 6f, 180f)]
        [TestCase(6, 12f, 240f)]
        public void EachShakingStepTakesItsShakeToken(int step, float amplitude, float durationMs)
        {
            shake.Shake(step, StartMs);

            Assert.IsTrue(shake.IsShaking);
            Assert.AreEqual(amplitude, shake.Wave.Amplitude);
            Assert.AreEqual(durationMs, shake.Wave.DurationMs);
            Assert.AreEqual(StartMs, shake.Wave.StartMs);
        }

        [Test]
        public void TheBoardSwingsAlongOneLineAndDiesAwayLinearly()
        {
            shake.Shake(6, StartMs);
            var direction = shake.Wave.Direction;

            for (var elapsedMs = 0f; elapsedMs <= 240f; elapsedMs += 1f)
            {
                shake.Tick(StartMs + elapsedMs);
                var offset = Offset;
                Assert.LessOrEqual(offset.magnitude, 12f * (1f - elapsedMs / 240f) + Tolerance, $"at {elapsedMs} ms");
                Assert.AreEqual(0f, offset.x * direction.y - offset.y * direction.x, Tolerance, $"at {elapsedMs} ms");
            }
        }

        [Test]
        public void TheSwingPeaksAQuarterSwingInAndTurnsBackAfterHalfASwing()
        {
            shake.Shake(6, StartMs);
            var direction = shake.Wave.Direction;

            shake.Tick(StartMs + QuarterSwingMs);
            AssertNear(direction * (12f * (1f - 10f / 240f)), Offset);

            shake.Tick(StartMs + 3f * QuarterSwingMs);
            AssertNear(-direction * (12f * (1f - 30f / 240f)), Offset);
        }

        [Test]
        public void TheShakeStartsAndEndsOnTheRestPosition()
        {
            shake.Shake(4, StartMs);

            shake.Tick(StartMs);
            Assert.AreEqual(RestPosition, Board);
            shake.Tick(StartMs + 170f);
            Assert.AreNotEqual(RestPosition, Board);
            shake.Tick(StartMs + 500f);

            Assert.AreEqual(RestPosition, Board);
            Assert.IsFalse(shake.IsShaking);
        }

        [Test]
        public void AWaitingShakeLeavesTheBoardAtRestUntilItStarts()
        {
            shake.Shake(6, StartMs + 400f);

            shake.Tick(StartMs);

            Assert.IsTrue(shake.IsShaking);
            Assert.AreEqual(RestPosition, Board);
        }

        [Test]
        public void ANewShakeReplacesARunningOneAndKeepsItsRest()
        {
            shake.Shake(4, StartMs);
            var first = shake.Wave.Direction;
            shake.Tick(StartMs + QuarterSwingMs);

            shake.Shake(6, StartMs + QuarterSwingMs);

            Assert.AreEqual(RestPosition, shake.Rest);
            Assert.AreEqual(12f, shake.Wave.Amplitude);
            Assert.AreNotEqual(first, shake.Wave.Direction);
            shake.Tick(StartMs + 2f * QuarterSwingMs);
            AssertNear(shake.Wave.Direction * (12f * (1f - 10f / 240f)), Offset);
            shake.Tick(StartMs + QuarterSwingMs + 240f);
            Assert.AreEqual(RestPosition, Board);
        }

        [Test]
        public void AStepWithoutShakeLeavesARunningShakeAlone()
        {
            shake.Shake(6, StartMs);
            var running = shake.Wave;

            shake.Shake(2, StartMs + QuarterSwingMs);

            Assert.AreEqual(running.Direction, shake.Wave.Direction);
            Assert.AreEqual(running.StartMs, shake.Wave.StartMs);
        }

        [Test]
        public void EveryShakeDrawsANewDirectionFromTheInjectedSeed()
        {
            var twin = new GameObject("Twin").AddComponent<BoardShake>();
            twin.transform.SetParent(root.transform, false);
            twin.Seed(7u);
            var other = new GameObject("Other").AddComponent<BoardShake>();
            other.transform.SetParent(root.transform, false);
            other.Seed(8u);
            var previous = Vector2.zero;

            for (var at = 0; at < 4; at++)
            {
                shake.Shake(6, StartMs);
                twin.Shake(6, StartMs);
                other.Shake(6, StartMs);
                var direction = shake.Wave.Direction;
                Assert.AreEqual(direction, twin.Wave.Direction);
                Assert.AreNotEqual(direction, other.Wave.Direction);
                Assert.AreNotEqual(previous, direction);
                Assert.AreEqual(1f, direction.magnitude, Tolerance);
                previous = direction;
            }
        }

        [Test]
        public void ReduceMotionShakesNothing()
        {
            shake.Configure(EffectLevel.High, true);

            shake.Shake(6, StartMs);
            shake.Tick(StartMs + QuarterSwingMs);

            Assert.IsFalse(shake.IsShaking);
            Assert.AreEqual(RestPosition, Board);
        }

        [Test]
        public void TurningReduceMotionOnLandsARunningShakeAtRest()
        {
            shake.Shake(6, StartMs);
            shake.Tick(StartMs + QuarterSwingMs);

            shake.Configure(EffectLevel.Medium, true);

            Assert.IsFalse(shake.IsShaking);
            Assert.AreEqual(RestPosition, Board);
        }

        [Test]
        public void AnEffectLevelChangeLandsARunningShakeAndTheSameSettingsDoNot()
        {
            shake.Shake(6, StartMs);
            shake.Tick(StartMs + QuarterSwingMs);

            shake.Configure(EffectLevel.Medium, false);
            Assert.IsTrue(shake.IsShaking);

            shake.Configure(EffectLevel.Low, false);
            Assert.IsFalse(shake.IsShaking);
            Assert.AreEqual(RestPosition, Board);
        }

        [Test]
        public void LandingEndsTheShakeOnItsRestPosition()
        {
            shake.Shake(5, StartMs);
            shake.Tick(StartMs + QuarterSwingMs);

            shake.Land();
            shake.Tick(StartMs + 2f * QuarterSwingMs);

            Assert.IsFalse(shake.IsShaking);
            Assert.AreEqual(RestPosition, Board);
        }

        [Test]
        public void OnlyTheBoardMoves()
        {
            var handAt = hand.transform.localPosition;
            var rootAt = root.transform.localPosition;

            shake.Shake(6, StartMs);
            shake.Tick(StartMs + QuarterSwingMs);

            Assert.AreNotEqual(RestPosition, Board);
            Assert.AreEqual(handAt, hand.transform.localPosition);
            Assert.AreEqual(rootAt, root.transform.localPosition);
        }

        [Test]
        public void ShakingSteppingAndLandingAllocateNothing()
        {
            var nowMs = StartMs;
            TestDelegate frame = () =>
            {
                shake.Shake(6, nowMs);
                for (var tick = 1; tick <= 4; tick++) shake.Tick(nowMs + tick * 16f);
                shake.Shake(4, nowMs + 64f);
                shake.Tick(nowMs + 80f);
                shake.Land();
                shake.Configure(EffectLevel.Medium, false);
                nowMs += 300f;
            };
            frame();

            Assert.That(frame, Allocates.Nothing);
        }

        [Test]
        public void AWaveWithoutReachDoesNotMove()
        {
            var still = new ShakeWave(Vector2.right, 0f, 0f, 240f);
            var instant = new ShakeWave(Vector2.right, 12f, 0f, 0f);

            Assert.IsFalse(still.Moves);
            Assert.IsFalse(instant.Moves);
            Assert.AreEqual(Vector2.zero, still.OffsetAt(QuarterSwingMs));
            Assert.AreEqual(Vector2.zero, instant.OffsetAt(0f));
        }

        [Test]
        public void AWaveIsStillBeforeItStartsAndAfterItEnds()
        {
            var wave = new ShakeWave(Vector2.up, 6f, StartMs, 180f);

            Assert.AreEqual(Vector2.zero, wave.OffsetAt(StartMs - QuarterSwingMs));
            Assert.AreEqual(Vector2.zero, wave.OffsetAt(StartMs));
            Assert.AreEqual(Vector2.zero, wave.OffsetAt(wave.EndMs));
            Assert.AreEqual(Vector2.zero, wave.OffsetAt(wave.EndMs + QuarterSwingMs));
            Assert.AreEqual(StartMs + 180f, wave.EndMs);
        }

        [TestCase(0f, 1f, 0f)]
        [TestCase(0.25f, 0f, 1f)]
        [TestCase(0.5f, -1f, 0f)]
        [TestCase(0.75f, 0f, -1f)]
        public void DirectionsComeFromTurns(float turns, float x, float y) => AssertNear(new Vector2(x, y), ShakeWave.DirectionAt(turns));

        static void AssertNear(Vector2 expected, Vector2 actual)
        {
            Assert.AreEqual(expected.x, actual.x, Tolerance, $"expected {expected}, got {actual}");
            Assert.AreEqual(expected.y, actual.y, Tolerance, $"expected {expected}, got {actual}");
        }
    }
}
