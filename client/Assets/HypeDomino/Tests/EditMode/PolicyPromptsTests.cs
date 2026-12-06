using HypeDomino.Game.Privacy;
using NUnit.Framework;

namespace HypeDomino.Tests.EditMode
{
    public sealed class PolicyPromptsTests
    {
        static readonly string[] EditorialOfNovember = { "2026-11-01", "2026-11-15" };

        [TestCase("2026-12-01", "2026-12-01", PolicyPrompt.None)]
        [TestCase("2026-11-01", "", PolicyPrompt.None)]
        [TestCase("2026-11-01", null, PolicyPrompt.None)]
        [TestCase("2026-11-01", "2026-12-01", PolicyPrompt.Notice)]
        [TestCase("2026-11-15", "2026-12-01", PolicyPrompt.Notice)]
        [TestCase("2026-10-01", "2026-12-01", PolicyPrompt.Consent)]
        [TestCase("", "2026-12-01", PolicyPrompt.Consent)]
        [TestCase(null, "2026-12-01", PolicyPrompt.Consent)]
        public void TheAcceptedVersionDecidesThePrompt(string accepted, string announced, PolicyPrompt prompt)
        {
            Assert.AreEqual(prompt, PolicyPrompts.For(accepted, announced, EditorialOfNovember));
        }

        [Test]
        public void WithoutEditorialVersionsEveryNewVersionAsksForConsent()
        {
            Assert.AreEqual(PolicyPrompt.Consent, PolicyPrompts.For("2026-11-01", "2026-12-01", new string[0]));
        }
    }
}
