### VOCABULARY
NOUNS: run, tool, workflow, submission, step, event, worker, action client, harness (stretch), observability,
ADJECTIVES: durable, crash-safe, resumable, stateful, concurrent, streaming, graceful (shutdown), configurable
MODULES: run store, run coordinator, step executor, model client, event stream, api
DOMAINS: failure policy, run state machine

### NOUN DEFINITOINS:
# Worker:
A Worker is a worker pool that owns the execution of a ready step. 
# Workflow:
A Workflow is a configuration that combines steps into a single run. 
# Harness:
A Harness is the infrastructure that manages the action client by controlling tools, memory, context, execution environment, and safety. It connects LLM models to external systems. 

### MODULE DEFINITIONS:
# Run Store:
The Run Store durably appends a run’s events, accepting only those the run’s state machine allows, and serves the run’s state at any ledger position.
# Scheduler:
The Scheduler leases ready steps to workers under a fenced, expiring lease, recorded in the Run Store, and reclaims steps whose leases lapse.
# Step Executor:
The Step Executor performs a leased step’s single action and reports the outcome, tagged with its lease epoch, to the Run Store.
# Action Client
The Action Client sends a model/tool request to a provider on behalf of the Step Executor and returns the response or the failure, without recording it or deciding what happens next. Models are recorded and never re-requested. Tools are re-executed under an idempotency key, or blocked if the tool is at_most_once.
# Event Stream:
The Event Stream lets subscribers follow a run’s recorded events from any ledger position, in ledger order.
# API: 
The API is the single entry point through which callers outside the engine idempotently submit work, read run state, cancel requests, and subscribe to run events.
# Run Coordinator"
The Run Coordinator reads a run’s state from the Run Store and appends the decision of what happens next: schedule steps, retry, complete, or fail the run.

### DOMAIN DEFINITIONS:
# Run State Machine
The Run State Machine defines a run’s events and states, and given a state and an event, returns the next state or the reason the event is illegal, including stale lease epochs.
# Failure Policy
The Failure Policy defines the error types and handling.
# Run Coordinator Decision Function
The Run Coordinator Decision Function is a state machine that will calculate the next action in a workflow.