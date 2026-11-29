using System;
using System.IO;
using HypeDomino.Content;
using HypeDomino.Core.Config;
using HypeDomino.Game;
using HypeDomino.UI.Rarity;
using Hypedomino.V1;
using NUnit.Framework;

namespace HypeDomino.Tests.EditMode
{
    public sealed class FeatureFlagDeliveryTests
    {
        string folder;
        FeatureFlags flags;
        FeatureFlagDelivery delivery;

        [SetUp]
        public void Create()
        {
            folder = Path.Combine(Path.GetTempPath(), "hd-flags-" + Guid.NewGuid().ToString("N"));
            flags = new FeatureFlags();
            delivery = new FeatureFlagDelivery(Config(flags));
        }

        [TearDown]
        public void DeleteFolder()
        {
            if (Directory.Exists(folder)) Directory.Delete(folder, true);
        }

        DeliveredConfig Config(FeatureFlags into) => new(new UnityConfigStore(folder), new ActiveRarityTable(RarityTable.LoadBuiltin()), into);

        FeatureFlags Restarted()
        {
            var restarted = new FeatureFlags();
            Config(restarted).LoadStored();
            return restarted;
        }

        static FeatureFlagSet Set(params FeatureFlag[] delivered)
        {
            var set = new FeatureFlagSet();
            set.Flags.AddRange(delivered);
            return set;
        }

        static FeatureFlagSet Published() => Set(
            new FeatureFlag { Key = "NewShop", Enabled = true },
            new FeatureFlag { Key = "ResultScreen", Variant = "compact" });

        static ServerHello Hello(HelloStatus status, FeatureFlagSet set) => new() { Status = status, FeatureFlags = set };

        [Test]
        public void UnknownKeysReadAsTheDefaultTheCallerGives()
        {
            Assert.AreEqual(0, flags.Count);
            Assert.IsFalse(flags.IsEnabled("NewShop", false));
            Assert.IsTrue(flags.IsEnabled("NewShop", true));
            Assert.AreEqual("classic", flags.Variant("ResultScreen", "classic"));
        }

        [Test]
        public void AnAcceptedHelloSetsEveryDeliveredFlag()
        {
            delivery.Read(Hello(HelloStatus.Accepted, Published()));

            Assert.AreEqual(2, flags.Count);
            Assert.IsTrue(flags.IsEnabled("NewShop", false));
            Assert.AreEqual("compact", flags.Variant("ResultScreen", "classic"));
            Assert.IsFalse(flags.IsEnabled("ResultScreen", false));
            Assert.AreEqual("classic", flags.Variant("NewShop", "classic"));
            Assert.IsTrue(flags.IsEnabled("OldShop", true));
        }

        [Test]
        public void AFlagDeliveredOffOverridesADefaultOfOn()
        {
            delivery.Read(Hello(HelloStatus.Accepted, Set(new FeatureFlag { Key = "NewShop", Enabled = false })));

            Assert.IsFalse(flags.IsEnabled("NewShop", true));
        }

        [Test]
        public void ADeliveredSetReplacesTheWholeEarlierSet()
        {
            delivery.Read(Hello(HelloStatus.Accepted, Published()));
            delivery.Read(Hello(HelloStatus.Accepted, Set(new FeatureFlag { Key = "ResultScreen", Variant = "classic" })));

            Assert.AreEqual(1, flags.Count);
            Assert.IsTrue(flags.IsEnabled("NewShop", true));
            Assert.AreEqual("classic", flags.Variant("ResultScreen", "compact"));

            delivery.Read(Hello(HelloStatus.Accepted, Set()));
            Assert.AreEqual(0, flags.Count);
        }

        [Test]
        public void AHelloWithoutFlagsOrNotAcceptedKeepsTheCurrentOnes()
        {
            delivery.Read(Hello(HelloStatus.Accepted, Published()));
            delivery.Read(Hello(HelloStatus.Accepted, null));
            delivery.Read(Hello(HelloStatus.UpdateRequired, Set()));
            delivery.Read(Hello(HelloStatus.Maintenance, Set()));

            Assert.AreEqual(2, flags.Count);
            Assert.IsTrue(flags.IsEnabled("NewShop", false));
        }

        [Test]
        public void TheDeliveredFlagsAreKeptOnTheDeviceForTheNextStart()
        {
            Assert.AreEqual(0, Restarted().Count);

            delivery.Read(Hello(HelloStatus.Accepted, Published()));
            var restarted = Restarted();

            Assert.AreEqual(2, restarted.Count);
            Assert.IsTrue(restarted.IsEnabled("NewShop", false));
            Assert.AreEqual("compact", restarted.Variant("ResultScreen", "classic"));

            delivery.Read(Hello(HelloStatus.Accepted, Set()));
            Assert.AreEqual(0, Restarted().Count);
        }

        [TestCase("not json")]
        [TestCase("{\"flags\":[{\"key\":\"\",\"enabled\":true}]}")]
        public void AStoredSetThatDoesNotReadKeepsNoFlags(string stored)
        {
            Directory.CreateDirectory(Path.Combine(folder, "config"));
            File.WriteAllText(Path.Combine(folder, "config", DeliveredConfig.FlagsName + ".json"), stored);

            var restarted = Restarted();

            Assert.AreEqual(0, restarted.Count);
            Assert.IsTrue(restarted.IsEnabled("NewShop", true));
        }
    }
}
