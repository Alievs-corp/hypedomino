using System;
using HypeDomino.Core.Config;
using HypeDomino.Net;
using HypeDomino.Net.Integrity;
using Hypedomino.V1;

namespace HypeDomino.Game.Training
{
    public sealed class TrainingStart
    {
        readonly Action<IntegrityPurpose, Action<IntegrityProof>> requestProof;
        readonly FeatureFlags flags;
        readonly Action<IntegrityProof> proved;
        readonly StartTrainingIntent intent = new();
        Session proving;

        public TrainingStart(Action<IntegrityPurpose, Action<IntegrityProof>> requestProof, FeatureFlags flags = null)
        {
            this.requestProof = requestProof;
            this.flags = flags;
            proved = Proved;
        }

        public bool Offered => flags.IsOn(FeatureFlagKeys.Training);
        public bool ProvingDevice => proving != null;

        public bool TryStart(Session session, Mode mode, BotLevel level)
        {
            if (!Offered || !session.Accepted || proving != null) return false;
            intent.Mode = mode;
            intent.Level = level;
            proving = session;
            requestProof(IntegrityPurpose.CasualMatch, proved);
            return true;
        }

        void Proved(IntegrityProof proof)
        {
            var session = proving;
            proving = null;
            if (session == null || !session.Accepted || !Offered) return;
            intent.Integrity = proof;
            session.Send(Envelope.PayloadOneofCase.StartTrainingIntent, intent);
        }
    }
}
