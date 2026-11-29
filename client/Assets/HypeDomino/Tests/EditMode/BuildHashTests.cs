using HypeDomino.Game;
using HypeDomino.Net;
using NUnit.Framework;
using UnityEngine;

namespace HypeDomino.Tests.EditMode
{
    public sealed class BuildHashTests
    {
        const string Guid = "0123456789ABCDEF0123456789abcdef";

        [Test]
        public void APlayerReportsItsBuildGuidInLowercase()
        {
            Assert.AreEqual("0123456789abcdef0123456789abcdef", BuildHash.Of(false, Guid));
        }

        [Test]
        public void APlayerTrimsTheBuildGuid()
        {
            Assert.AreEqual("0123456789abcdef0123456789abcdef", BuildHash.Of(false, $" {Guid}\n"));
        }

        [Test]
        public void TheEditorReportsNoBuildHash()
        {
            Assert.AreEqual(string.Empty, BuildHash.Of(true, Guid));
        }

        [TestCase(null)]
        [TestCase("")]
        [TestCase("  ")]
        public void APlayerWithoutABuildGuidReportsNoBuildHash(string buildGuid)
        {
            Assert.AreEqual(string.Empty, BuildHash.Of(false, buildGuid));
        }

        [Test]
        public void TheCurrentHashInTheEditorIsEmpty()
        {
            Assert.AreEqual(string.Empty, BuildHash.Current);
        }

        [Test]
        public void TheHelloCarriesTheBuildHash()
        {
            var hello = NetBoot.Hello("access-1", RuntimePlatform.Android, 0, BuildHash.Of(false, Guid));

            Assert.AreEqual("0123456789abcdef0123456789abcdef", hello.BuildHash);
        }

        [Test]
        public void AHelloWithoutABuildHashSendsAnEmptyOne()
        {
            Assert.AreEqual(string.Empty, NetBoot.Hello("access-1", RuntimePlatform.Android, 0, null).BuildHash);
        }
    }
}
