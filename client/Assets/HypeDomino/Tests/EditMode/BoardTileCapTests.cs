using HypeDomino.UI.Board;
using HypeDomino.UI.Screens;
using NUnit.Framework;

namespace HypeDomino.Tests.EditMode
{
    public sealed class BoardTileCapTests
    {
        const float Tolerance = 0.01f;

        static float PixelsPerUnit(float shortSidePixels) => shortSidePixels / ScreenView.ReferenceShortSide;

        [TestCase(828f, 166.96f)]
        [TestCase(1080f, 128f)]
        [TestCase(1440f, 96f)]
        public void TheCapIs128PixelsInUnitsOfTheShortSide(float shortSidePixels, float units)
        {
            Assert.AreEqual(units, BoardTileCap.Units(PixelsPerUnit(shortSidePixels)), Tolerance);
        }

        [Test]
        public void TheCapIs128PixelsOnScreenAtAnyDeviceScale()
        {
            for (var shortSide = 480f; shortSide <= 2160f; shortSide += 120f)
            {
                var pixelsPerUnit = PixelsPerUnit(shortSide);
                Assert.AreEqual(BoardTileCap.ShortSidePixels, BoardTileCap.Units(pixelsPerUnit) * pixelsPerUnit, Tolerance, $"short side {shortSide} px");
            }
        }

        [Test]
        public void WithoutACanvasScaleTheCapIs128Units()
        {
            Assert.AreEqual(BoardTileCap.ShortSidePixels, BoardTileCap.Units(0f));
            Assert.AreEqual(BoardTileCap.ShortSidePixels, BoardTileCap.Units(1f));
        }
    }
}
