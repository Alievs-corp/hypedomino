using System;
using System.Collections.Generic;
using Google.Protobuf;
using HypeDomino.Game.Training;
using HypeDomino.Net;
using HypeDomino.Net.Integrity;
using Hypedomino.V1;
using NUnit.Framework;

namespace HypeDomino.Tests.EditMode
{
    public sealed class TrainingStartTests
    {
        const ulong Nonce = 0x5EED_0074_0000_0004;

        sealed class FakeTransport : IFrameTransport
        {
            readonly Queue<byte[]> incoming = new();

            public List<byte[]> Sent { get; } = new();

            public void Send(ReadOnlySpan<byte> frame) => Sent.Add(frame.ToArray());

            public bool TryReceive(out ReadOnlySpan<byte> frame)
            {
                frame = default;
                if (incoming.Count == 0) return false;
                frame = incoming.Dequeue();
                return true;
            }

            public void Deliver(Envelope.PayloadOneofCase payload, IMessage message) =>
                incoming.Enqueue(new FrameWriter(Session.MaxSentFrameBytes).Write(new FrameHeader(Session.ProtocolVersion, 0, 0, Nonce), payload, message).ToArray());
        }

        sealed class ProofDesk
        {
            public readonly List<IntegrityPurpose> Purposes = new();
            public readonly List<Action<IntegrityProof>> Answers = new();

            public void Request(IntegrityPurpose purpose, Action<IntegrityProof> done)
            {
                Purposes.Add(purpose);
                Answers.Add(done);
            }
        }

        FakeTransport transport;
        Session session;
        ProofDesk proofs;
        TrainingStart training;

        [SetUp]
        public void Build()
        {
            transport = new FakeTransport();
            session = new Session();
            proofs = new ProofDesk();
            training = new TrainingStart(proofs.Request);
            Accept();
        }

        void Accept()
        {
            session.Hello(transport, new ClientHello());
            transport.Deliver(Envelope.PayloadOneofCase.ServerHello, new ServerHello { Status = HelloStatus.Accepted, SessionNonce = Nonce });
            session.Poll();
            Assert.IsTrue(session.Accepted);
            transport.Sent.Clear();
        }

        Envelope SentAt(int index) => Envelope.Parser.ParseFrom(transport.Sent[index]);

        static IntegrityProof PlayProof(string token) => new() { PlayIntegrityToken = token };

        [Test]
        public void AStartAsksForACasualMatchProofAndSendsItWithTheIntent()
        {
            Assert.IsTrue(training.TryStart(session, Mode._2V2, BotLevel.Hard));

            CollectionAssert.AreEqual(new[] { IntegrityPurpose.CasualMatch }, proofs.Purposes);
            Assert.IsTrue(training.ProvingDevice);
            Assert.IsEmpty(transport.Sent);

            proofs.Answers[0](PlayProof("token"));

            Assert.IsFalse(training.ProvingDevice);
            Assert.AreEqual(1, transport.Sent.Count);
            var sent = SentAt(0);
            Assert.AreEqual(Envelope.PayloadOneofCase.StartTrainingIntent, sent.PayloadCase);
            Assert.AreEqual(0UL, sent.Sequence);
            Assert.AreEqual(Mode._2V2, sent.StartTrainingIntent.Mode);
            Assert.AreEqual(BotLevel.Hard, sent.StartTrainingIntent.Level);
            Assert.AreEqual("token", sent.StartTrainingIntent.Integrity.PlayIntegrityToken);
        }

        [Test]
        public void ADeviceWithoutAProofStillSendsTheStartAndTheServerDecides()
        {
            Assert.IsTrue(training.TryStart(session, Mode._1V1, BotLevel.Easy));
            proofs.Answers[0](null);

            var sent = SentAt(0).StartTrainingIntent;
            Assert.IsNull(sent.Integrity);
            Assert.AreEqual(BotLevel.Easy, sent.Level);
        }

        [Test]
        public void ASecondStartWaitsForTheFirstProof()
        {
            Assert.IsTrue(training.TryStart(session, Mode._1V1, BotLevel.Medium));

            Assert.IsFalse(training.TryStart(session, Mode._2V2, BotLevel.Hard));
            Assert.AreEqual(1, proofs.Answers.Count);

            proofs.Answers[0](PlayProof("first"));
            Assert.IsTrue(training.TryStart(session, Mode._2V2, BotLevel.Hard));
            proofs.Answers[1](null);

            Assert.AreEqual(2, transport.Sent.Count);
            Assert.AreEqual(Mode._2V2, SentAt(1).StartTrainingIntent.Mode);
            Assert.IsNull(SentAt(1).StartTrainingIntent.Integrity);
        }

        [Test]
        public void NoStartBeforeAnAcceptedHello()
        {
            var unaccepted = new Session();

            Assert.IsFalse(training.TryStart(unaccepted, Mode._1V1, BotLevel.Easy));

            Assert.IsEmpty(proofs.Purposes);
        }

        [Test]
        public void AProofThatArrivesAfterTheConnectionDroppedSendsNothing()
        {
            Assert.IsTrue(training.TryStart(session, Mode._1V1, BotLevel.Easy));
            session.Hello(transport, new ClientHello());
            transport.Sent.Clear();

            proofs.Answers[0](PlayProof("late"));

            Assert.IsEmpty(transport.Sent);
            Assert.IsFalse(training.ProvingDevice);
        }
    }
}
