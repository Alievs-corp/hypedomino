using System;
using HypeDomino.Net;

namespace HypeDomino.Game.Lobby
{
    public sealed class AppealForm
    {
        readonly AppealSender sender;
        readonly Action<AppealResult> finish;
        long sending;

        public AppealForm(AppealSender sender)
        {
            this.sender = sender ?? throw new ArgumentNullException(nameof(sender));
            finish = Finish;
        }

        public event Action Changed;

        public SanctionAppeal Grant { get; private set; }
        public bool Shown { get; private set; }
        public string Text { get; private set; } = string.Empty;
        public bool Settled { get; private set; }
        public string MessageKey { get; private set; }
        public bool Busy => sender.Busy;
        public bool CanSubmit => Shown && !Settled && !sender.Busy;

        public void Offer(SanctionAppeal grant)
        {
            var shown = grant.Offered;
            if (shown == Shown && (!shown || grant.Token == Grant.Token)) return;
            if (shown && grant.SanctionId != Grant.SanctionId) Restart();
            Shown = shown;
            if (shown) Grant = grant;
            Changed?.Invoke();
        }

        public void Edit(string typed)
        {
            typed ??= string.Empty;
            if (Settled || typed == Text) return;
            Text = typed;
            MessageKey = null;
            Changed?.Invoke();
        }

        public bool Submit()
        {
            if (!CanSubmit || !sender.Send(Grant, Text, finish)) return false;
            sending = Grant.SanctionId;
            Changed?.Invoke();
            return true;
        }

        void Restart()
        {
            Text = string.Empty;
            Settled = false;
            MessageKey = null;
        }

        void Finish(AppealResult result)
        {
            if (sending == Grant.SanctionId)
            {
                MessageKey = result.MessageKey;
                Settled = result.Settles;
            }
            Changed?.Invoke();
        }
    }
}
