# QA-04 · notification shutdown regression

Use an isolated synthetic QA network with MongoDB, RabbitMQ and Mailpit.
Keep SMS, push and WhatsApp disabled. Never substitute a production broker.
Check host and VM headroom before each start. Use only a disposable notification
container owned by this test. Rebuild the binary from the candidate source first.

1. Start the candidate and require a successful GET of /readyz on port 8081
   inside the container. Check that both event and retry RabbitMQ workers started.
2. Wait two seconds, then send SIGTERM via Docker stop with an indefinite
   engine grace period and a 45-second client timeout. Keep dependencies alive.
3. Require the container to have exited with code zero, OOMKilled false and
   no restart. Check worker errors and the gRPC stop event. That log alone
   precedes deferred AMQP cleanup and cannot establish process exit.
4. Repeat for three consecutive starts. Record elapsed stop times and exit
   codes. On timeout retain dependencies for diagnosis and stop the sequence.
   Stop owned dependencies in reverse order after success.

On 24 December 2026 the original QA container exceeded 45 seconds after
SIGTERM. The diagnostic SIGQUIT ended the stuck process with exit 2. The
stack showed Channel.Close and two Channel.Cancel calls waiting on the same
AMQP channel. ConsumeWithContext launched asynchronous cancels that could
overlap channel shutdown. The revised consumers use the existing context
select loops and leave broker cancellation to channel closure after worker exit.

A separate QA container with the rebuilt binary passed three cycles in
0.28, 0.28 and 0.29 seconds, all exit 0. This covers idle shutdown. In-flight
delivery, redelivery and full Compose role switching remain separate checks.
