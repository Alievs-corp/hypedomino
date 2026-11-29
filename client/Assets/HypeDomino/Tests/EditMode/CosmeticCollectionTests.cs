using System.IO;
using HypeDomino.UI.Cosmetics;
using HypeDomino.UI.Rarity;
using NUnit.Framework;

namespace HypeDomino.Tests.EditMode
{
    public sealed class CosmeticCollectionTests
    {
        const string RarityDefaultsPath = "Assets/HypeDomino/UI/Rarity/Resources/rarity-defaults.json";

        const string ManifestJson = @"{""schemaVersion"":1,""manifestVersion"":5,""items"":[
{""id"":""avatar.starter"",""type"":""avatar"",""rarityId"":""common"",""availability"":""live"",""staticAddress"":""cosmetic/avatar/starter/static"",""sources"":[{""type"":""default""}]},
{""id"":""frame.starter"",""type"":""frame"",""rarityId"":""common"",""availability"":""live"",""staticAddress"":""cosmetic/frame/starter/static"",""sources"":[{""type"":""default""}]},
{""id"":""avatar.comet_fox"",""type"":""avatar"",""rarityId"":""rare"",""availability"":""live"",""staticAddress"":""cosmetic/avatar/comet_fox/static"",""sources"":[{""type"":""shop"",""ref"":""offer.avatar_comet_fox""}]},
{""id"":""avatar.moon_owl"",""type"":""avatar"",""rarityId"":""rare"",""availability"":""retired"",""staticAddress"":""cosmetic/avatar/moon_owl/static"",""sources"":[{""type"":""event"",""ref"":""event.moon""}]},
{""id"":""avatar.paper_kite"",""type"":""avatar"",""rarityId"":""epic"",""availability"":""disabled"",""staticAddress"":""cosmetic/avatar/paper_kite/static"",""sources"":[{""type"":""pass"",""ref"":""pass.s1.10""}]},
{""id"":""emoji.smile"",""type"":""emoji"",""rarityId"":""common"",""availability"":""live"",""staticAddress"":""cosmetic/emoji/smile/static"",""sources"":[{""type"":""default""}]},
{""id"":""emoji.wave"",""type"":""emoji"",""rarityId"":""common"",""availability"":""live"",""staticAddress"":""cosmetic/emoji/wave/static"",""sources"":[{""type"":""raffle"",""ref"":""raffle.wave""},{""type"":""mission"",""ref"":""mission.wave""},{""type"":""event"",""ref"":""event.wave""}]}]}";

        const string InventoryJson = @"{""items"":[
{""id"":""avatar.starter"",""type"":""avatar"",""source_type"":""default""},
{""id"":""frame.starter"",""type"":""frame"",""source_type"":""default""},
{""id"":""emoji.smile"",""type"":""emoji"",""source_type"":""default""},
{""id"":""avatar.moon_owl"",""type"":""avatar"",""source_type"":""event"",""source_ref"":""event.moon"",""granted_at"":""2026-11-01T10:00:00Z""},
{""id"":""avatar.paper_kite"",""type"":""avatar"",""source_type"":""pass"",""source_ref"":""pass.s1.10"",""granted_at"":""2026-11-02T10:00:00Z""}],
""loadout"":{""avatar"":""avatar.moon_owl"",""frame"":""frame.starter"",""emojis"":[""emoji.smile""]}}";

        const string SortManifestJson = @"{""schemaVersion"":1,""manifestVersion"":6,""items"":[
{""id"":""avatar.c1"",""type"":""avatar"",""rarityId"":""common"",""availability"":""live"",""staticAddress"":""cosmetic/avatar/c1/static"",""sources"":[{""type"":""default""}]},
{""id"":""avatar.r1"",""type"":""avatar"",""rarityId"":""rare"",""availability"":""live"",""staticAddress"":""cosmetic/avatar/r1/static"",""sources"":[{""type"":""shop""}]},
{""id"":""avatar.e1"",""type"":""avatar"",""rarityId"":""epic"",""availability"":""live"",""staticAddress"":""cosmetic/avatar/e1/static"",""sources"":[{""type"":""shop""}]},
{""id"":""avatar.c2"",""type"":""avatar"",""rarityId"":""common"",""availability"":""live"",""staticAddress"":""cosmetic/avatar/c2/static"",""sources"":[{""type"":""shop""}]},
{""id"":""avatar.r2"",""type"":""avatar"",""rarityId"":""rare"",""availability"":""retired"",""staticAddress"":""cosmetic/avatar/r2/static"",""sources"":[{""type"":""event""}]},
{""id"":""avatar.l1"",""type"":""avatar"",""rarityId"":""legendary"",""availability"":""live"",""staticAddress"":""cosmetic/avatar/l1/static"",""sources"":[{""type"":""pass""}]},
{""id"":""avatar.x1"",""type"":""avatar"",""rarityId"":""ancient"",""availability"":""live"",""staticAddress"":""cosmetic/avatar/x1/static"",""sources"":[{""type"":""shop""}]},
{""id"":""avatar.c3"",""type"":""avatar"",""rarityId"":""common"",""availability"":""live"",""staticAddress"":""cosmetic/avatar/c3/static"",""sources"":[{""type"":""shop""}]},
{""id"":""avatar.r3"",""type"":""avatar"",""rarityId"":""rare"",""availability"":""live"",""staticAddress"":""cosmetic/avatar/r3/static"",""sources"":[{""type"":""shop""}]},
{""id"":""avatar.d1"",""type"":""avatar"",""rarityId"":""mythic"",""availability"":""disabled"",""staticAddress"":""cosmetic/avatar/d1/static"",""sources"":[{""type"":""shop""}]},
{""id"":""emoji.c1"",""type"":""emoji"",""rarityId"":""common"",""availability"":""live"",""staticAddress"":""cosmetic/emoji/c1/static"",""sources"":[{""type"":""default""}]},
{""id"":""emoji.l1"",""type"":""emoji"",""rarityId"":""legendary"",""availability"":""live"",""staticAddress"":""cosmetic/emoji/l1/static"",""sources"":[{""type"":""shop""}]},
{""id"":""emoji.r1"",""type"":""emoji"",""rarityId"":""rare"",""availability"":""live"",""staticAddress"":""cosmetic/emoji/r1/static"",""sources"":[{""type"":""shop""}]},
{""id"":""emoji.c2"",""type"":""emoji"",""rarityId"":""common"",""availability"":""live"",""staticAddress"":""cosmetic/emoji/c2/static"",""sources"":[{""type"":""shop""}]},
{""id"":""emoji.e1"",""type"":""emoji"",""rarityId"":""epic"",""availability"":""live"",""staticAddress"":""cosmetic/emoji/e1/static"",""sources"":[{""type"":""shop""}]}]}";

        const string SortInventoryJson = @"{""items"":[
{""id"":""avatar.c1""},{""id"":""avatar.r1""},{""id"":""avatar.c2""},{""id"":""avatar.x1""},{""id"":""avatar.c3""},{""id"":""avatar.d1""},
{""id"":""emoji.c1""},{""id"":""emoji.l1""},{""id"":""emoji.r1""},{""id"":""emoji.c2""}],
""loadout"":{""avatar"":""avatar.c2"",""emojis"":[""emoji.c2"",""emoji.r1"",""emoji.c1""]},""emoji_slots"":4}";

        static RarityTable Rarities() => RarityTable.Parse(File.ReadAllText(RarityDefaultsPath));

        static CosmeticCollection Collection(string type, string rarityId = null, bool withInventory = true)
        {
            Assert.IsTrue(CosmeticManifest.TryParse(ManifestJson, out var manifest));
            var collection = new CosmeticCollection(manifest);
            if (withInventory) collection.Show(InventoryReply.FromJson(InventoryJson));
            collection.Filter(type, rarityId);
            return collection;
        }

        static CosmeticCollection Sorted(string type, RarityTable rarities, string rarityId = null)
        {
            Assert.IsTrue(CosmeticManifest.TryParse(SortManifestJson, out var manifest));
            var collection = new CosmeticCollection(manifest, rarities);
            collection.Show(InventoryReply.FromJson(SortInventoryJson));
            collection.Filter(type, rarityId);
            return collection;
        }

        static string[] Ids(CosmeticCollection collection)
        {
            var ids = new string[collection.Count];
            for (var at = 0; at < ids.Length; at++) ids[at] = collection[at].Item.Id;
            return ids;
        }

        static bool[] Equipped(CosmeticCollection collection)
        {
            var equipped = new bool[collection.Count];
            for (var at = 0; at < equipped.Length; at++) equipped[at] = collection[at].Equipped;
            return equipped;
        }

        static bool[] Held(CosmeticCollection collection)
        {
            var held = new bool[collection.Count];
            for (var at = 0; at < held.Length; at++) held[at] = collection[at].Held;
            return held;
        }

        [Test]
        public void BeforeTheServerReplyATabListsTheLiveAndRetiredItemsOfItsTypeInManifestOrder()
        {
            Assert.AreEqual(new[] { "avatar.starter", "avatar.comet_fox", "avatar.moon_owl" }, Ids(Collection(CosmeticAddresses.Avatar, withInventory: false)));
            Assert.AreEqual(new[] { "frame.starter" }, Ids(Collection(CosmeticAddresses.Frame)));
            Assert.AreEqual(0, Collection(CosmeticAddresses.Table).Count);
        }

        [Test]
        public void AHeldDisabledItemIsNotShown()
        {
            CollectionAssert.DoesNotContain(Ids(Collection(CosmeticAddresses.Avatar)), "avatar.paper_kite");
            CollectionAssert.DoesNotContain(Ids(Collection(CosmeticAddresses.Avatar, "epic")), "avatar.paper_kite");
            CollectionAssert.DoesNotContain(Ids(Sorted(CosmeticAddresses.Avatar, Rarities())), "avatar.d1");
        }

        [Test]
        public void HeldAndEquippedComeFromTheServerReply()
        {
            var avatars = Collection(CosmeticAddresses.Avatar);

            Assert.AreEqual(new[] { "avatar.moon_owl", "avatar.starter", "avatar.comet_fox" }, Ids(avatars));
            Assert.AreEqual(new[] { true, true, false }, Held(avatars));
            Assert.AreEqual(new[] { true, false, false }, Equipped(avatars));
        }

        [Test]
        public void ARetiredItemIsNoLongerObtainable()
        {
            var avatars = Collection(CosmeticAddresses.Avatar);

            Assert.IsFalse(avatars[0].Obtainable);
            Assert.IsTrue(avatars[1].Obtainable);
            Assert.IsTrue(avatars[2].Obtainable);
        }

        [Test]
        public void EquippedEmojiAreMarkedFromTheLoadoutList()
        {
            var emoji = Collection(CosmeticAddresses.Emoji);

            Assert.AreEqual(new[] { "emoji.smile", "emoji.wave" }, Ids(emoji));
            Assert.IsTrue(emoji[0].Equipped);
            Assert.IsFalse(emoji[1].Equipped);
            Assert.IsFalse(emoji[1].Held);
        }

        [Test]
        public void TheRarityFilterKeepsOneTierAndAnEmptyFilterKeepsAll()
        {
            var avatars = Collection(CosmeticAddresses.Avatar, "rare");
            Assert.AreEqual(new[] { "avatar.moon_owl", "avatar.comet_fox" }, Ids(avatars));

            avatars.Filter(CosmeticAddresses.Avatar, "");
            Assert.AreEqual(3, avatars.Count);

            avatars.Filter(CosmeticAddresses.Avatar, "mythic");
            Assert.AreEqual(0, avatars.Count);
        }

        [Test]
        public void BeforeTheServerReplyNothingIsHeldOrEquipped()
        {
            var avatars = Collection(CosmeticAddresses.Avatar, withInventory: false);

            Assert.AreEqual(3, avatars.Count);
            for (var at = 0; at < avatars.Count; at++)
            {
                Assert.IsFalse(avatars[at].Held);
                Assert.IsFalse(avatars[at].Equipped);
                Assert.IsFalse(avatars.TryEquip(at, out _));
            }
        }

        [Test]
        public void AHeldItemThatIsNotWornGivesTheEquipIntent()
        {
            var avatars = Collection(CosmeticAddresses.Avatar);

            Assert.IsTrue(avatars.TryEquip(1, out var request));
            Assert.AreEqual(@"{""slot"":""avatar"",""items"":[""avatar.starter""]}", request.ToJson());
            Assert.AreEqual("/inventory/equip", CosmeticCollection.EquipPath);
        }

        [Test]
        public void NoIntentForAnItemNotHeldAlreadyWornOrOutOfRange()
        {
            var avatars = Collection(CosmeticAddresses.Avatar);

            Assert.IsFalse(avatars.TryEquip(2, out var notHeld));
            Assert.IsNull(notHeld);
            Assert.IsFalse(avatars.TryEquip(0, out _));
            Assert.IsFalse(avatars.TryEquip(-1, out _));
            Assert.IsFalse(avatars.TryEquip(3, out _));
        }

        [Test]
        public void AnEmojiNotHeldGivesNoIntent()
        {
            var emoji = Collection(CosmeticAddresses.Emoji);

            Assert.IsFalse(emoji.TryEquip(1, out var request));
            Assert.IsNull(request);
        }

        [TestCase(2, 1, true, @"{""slot"":""emoji"",""items"":[""emoji.smile"",""emoji.wave""]}")]
        [TestCase(1, 1, false, null)]
        [TestCase(0, 1, false, null)]
        [TestCase(2, 0, true, @"{""slot"":""emoji"",""items"":[]}")]
        [TestCase(1, 0, true, @"{""slot"":""emoji"",""items"":[]}")]
        public void AHeldEmojiTogglesInTheSlotListUpToTheSlotCount(int slots, int index, bool sent, string json)
        {
            var emoji = Collection(CosmeticAddresses.Emoji);
            emoji.Show(InventoryReply.FromJson(@"{""items"":[{""id"":""emoji.smile""},{""id"":""emoji.wave""}],""loadout"":{""emojis"":[""emoji.smile""]},""emoji_slots"":" + slots + "}"));

            Assert.AreEqual(sent, emoji.TryEquip(index, out var request));
            Assert.AreEqual(json, request?.ToJson());
        }

        [Test]
        public void TheIntentChangesNothingUntilTheServerAnswers()
        {
            var avatars = Collection(CosmeticAddresses.Avatar);

            Assert.IsTrue(avatars.TryEquip(1, out _));
            Assert.AreEqual(new[] { "avatar.moon_owl", "avatar.starter", "avatar.comet_fox" }, Ids(avatars));
            Assert.AreEqual(new[] { true, false, false }, Equipped(avatars));

            avatars.Apply(EquipReply.FromJson(@"{""loadout"":{""avatar"":""avatar.starter"",""frame"":""frame.starter"",""emojis"":[""emoji.smile""]}}"));

            Assert.AreEqual(new[] { "avatar.starter", "avatar.moon_owl", "avatar.comet_fox" }, Ids(avatars));
            Assert.AreEqual(new[] { true, false, false }, Equipped(avatars));
        }

        [Test]
        public void AnItemNotHeldShowsTheWaysToEarnItFromItsSources()
        {
            var avatars = Collection(CosmeticAddresses.Avatar);

            Assert.AreEqual("avatar.comet_fox", avatars[2].Item.Id);
            Assert.AreEqual(new[] { "shop" }, avatars[2].EarnPaths);
            Assert.AreEqual(new[] { "shop" }, avatars[2].Item.Sources);
        }

        [Test]
        public void AnUnknownSourceTypeIsSkippedAndTheOthersKeepManifestOrder()
        {
            var emoji = Collection(CosmeticAddresses.Emoji);

            Assert.AreEqual(new[] { "mission", "event" }, emoji[1].EarnPaths);
        }

        [Test]
        public void AHeldItemShowsNoWayToEarnIt()
        {
            var avatars = Collection(CosmeticAddresses.Avatar);

            Assert.AreEqual(new[] { "default" }, avatars[1].Item.Sources);
            Assert.IsEmpty(avatars[1].EarnPaths);
            Assert.IsEmpty(avatars[0].EarnPaths);
        }

        [Test]
        public void ARetiredItemNotHeldShowsNoWayToEarnIt()
        {
            var avatars = Collection(CosmeticAddresses.Avatar);

            avatars.Show(InventoryReply.FromJson(@"{""items"":[{""id"":""avatar.starter""}],""loadout"":{""avatar"":""avatar.starter""}}"));

            Assert.AreEqual("avatar.moon_owl", avatars[2].Item.Id);
            Assert.IsFalse(avatars[2].Held);
            Assert.AreEqual(new[] { "event" }, avatars[2].Item.Sources);
            Assert.IsEmpty(avatars[2].EarnPaths);
        }

        [Test]
        public void ANewInventoryReplyReplacesWhatWasHeld()
        {
            var avatars = Collection(CosmeticAddresses.Avatar);

            avatars.Show(InventoryReply.FromJson(@"{""items"":[{""id"":""avatar.starter""},{""id"":""avatar.comet_fox""}],""loadout"":{""avatar"":""avatar.comet_fox""}}"));

            Assert.AreEqual(new[] { "avatar.comet_fox", "avatar.starter", "avatar.moon_owl" }, Ids(avatars));
            Assert.AreEqual(new[] { true, true, false }, Held(avatars));
            Assert.AreEqual(new[] { true, false, false }, Equipped(avatars));
        }

        [Test]
        public void EquippedItemsComeFirstThenHeldThenTheRest()
        {
            var avatars = Sorted(CosmeticAddresses.Avatar, Rarities());

            Assert.AreEqual(new[] { true, false, false, false, false, false, false, false, false }, Equipped(avatars));
            Assert.AreEqual(new[] { true, true, true, true, true, false, false, false, false }, Held(avatars));
        }

        [Test]
        public void InsideEachGroupAHigherRarityComesFirstAndAnUnknownRarityLast()
        {
            var avatars = Sorted(CosmeticAddresses.Avatar, Rarities());

            Assert.AreEqual(new[]
            {
                "avatar.c2",
                "avatar.r1", "avatar.c1", "avatar.c3", "avatar.x1",
                "avatar.l1", "avatar.e1", "avatar.r2", "avatar.r3",
            }, Ids(avatars));
        }

        [Test]
        public void ManifestOrderBreaksTiesAndIsTheOnlyOrderInsideAGroupWithoutARarityTable()
        {
            Assert.AreEqual(new[]
            {
                "avatar.c2",
                "avatar.c1", "avatar.r1", "avatar.x1", "avatar.c3",
                "avatar.e1", "avatar.r2", "avatar.l1", "avatar.r3",
            }, Ids(Sorted(CosmeticAddresses.Avatar, null)));
        }

        [Test]
        public void TheRarityFilterKeepsTheSortedOrderOfWhatItKeeps()
        {
            Assert.AreEqual(new[] { "avatar.r1", "avatar.r2", "avatar.r3" }, Ids(Sorted(CosmeticAddresses.Avatar, Rarities(), "rare")));
            Assert.AreEqual(new[] { "avatar.c2", "avatar.c1", "avatar.c3" }, Ids(Sorted(CosmeticAddresses.Avatar, Rarities(), "common")));
        }

        [Test]
        public void EveryWornEmojiLeadsTheTabByRarityThenManifestOrderNotBySlotOrder()
        {
            var emoji = Sorted(CosmeticAddresses.Emoji, Rarities());

            Assert.AreEqual(new[] { "emoji.r1", "emoji.c1", "emoji.c2", "emoji.l1", "emoji.e1" }, Ids(emoji));
            Assert.AreEqual(new[] { true, true, true, false, false }, Equipped(emoji));
            Assert.AreEqual(new[] { true, true, true, true, false }, Held(emoji));
        }

        [Test]
        public void TheOrderIsComputedAgainWhenTheServerLoadoutArrives()
        {
            var avatars = Sorted(CosmeticAddresses.Avatar, Rarities());
            Assert.IsTrue(avatars.TryEquip(1, out var request));
            Assert.AreEqual(@"{""slot"":""avatar"",""items"":[""avatar.r1""]}", request.ToJson());
            Assert.AreEqual("avatar.c2", avatars[0].Item.Id);

            avatars.Apply(EquipReply.FromJson(@"{""loadout"":{""avatar"":""avatar.r1"",""emojis"":[]}}"));

            Assert.AreEqual(new[]
            {
                "avatar.r1",
                "avatar.c1", "avatar.c2", "avatar.c3", "avatar.x1",
                "avatar.l1", "avatar.e1", "avatar.r2", "avatar.r3",
            }, Ids(avatars));
        }

        [Test]
        public void WornEmojiAreSortedAgainWhenTheServerLoadoutArrives()
        {
            var emoji = Sorted(CosmeticAddresses.Emoji, Rarities());

            emoji.Apply(EquipReply.FromJson(@"{""loadout"":{""emojis"":[""emoji.c2"",""emoji.l1""]}}"));

            Assert.AreEqual(new[] { "emoji.l1", "emoji.c2", "emoji.r1", "emoji.c1", "emoji.e1" }, Ids(emoji));
            Assert.AreEqual(new[] { true, true, false, false, false }, Equipped(emoji));
        }
    }
}
