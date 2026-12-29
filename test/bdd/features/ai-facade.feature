# The public pkg/ai facade turns a question into CQL and hands it back to the
# caller; it never runs what it writes.
#
# The model is a fake that speaks the OpenAI chat completions and Responses
# APIs and answers from a script, so every scenario runs the real conversation, tool calls
# included, without a network or a cluster. The schema is a cache built in the
# step definitions, not a live session.
#
# Nothing is persisted: each scenario builds its own fake model and assistant,
# which are discarded with it, so the scenarios need no teardown and may run in
# any order.
#
# The steps live in pkg/ai (pkg/ai/facade_bdd_test.go) because building an
# assistant on a schema cache rather than a session is unexported.

Feature: Asking the AI assistant for CQL

  Background:
    Given a connection whose schema has the table "shop.orders"

  Scenario: A read question returns a statement that only reads
    Given the model will write a "SELECT" on "shop.orders"
    When I ask "show me order 42"
    Then the answer is the CQL "SELECT * FROM shop.orders WHERE id = 42;"
    And the answer does not change data

  Scenario: A question that changes data is returned, not run
    Given the model will write a "DELETE" on "shop.orders"
    When I ask "delete order 42"
    Then the answer is the CQL "DELETE FROM shop.orders WHERE id = 42;"
    And the answer changes data
    And nothing was sent to the model after it wrote the statement

  Scenario: The model asks which table, and the reply finishes the answer
    Given the model will ask which "table" of "orders, order_items"
    And the model will then write a "SELECT" on "shop.orders"
    When I ask "show me some orders"
    Then the assistant asks which "table" with the options "orders, order_items"
    When I reply "orders"
    Then the answer is the CQL "SELECT * FROM shop.orders WHERE id = 42;"

  Scenario: Two connections do not see each other's schema
    Given a second connection whose schema has the table "billing.invoices"
    When both connections are asked to list their keyspaces at the same time
    Then the first connection's model is told only of keyspace "shop"
    And the second connection's model is told only of keyspace "billing"

  Scenario Outline: An assistant cannot be built without a provider that answers
    When I build an assistant for the provider "<provider>" with no key or URL
    Then building fails because no provider is configured

    Examples:
      | provider |
      |          |
      | openai   |
      | ollama   |
      | mock     |
      | nonesuch |

  Scenario: A reply to a conversation the assistant never started is refused
    When I reply "orders" to the conversation "no-such-conversation"
    Then the reply fails

  # A 429 is retried, with backoff, before it is reported, so it is left to
  # the unit tests of how refusals are sorted rather than waited for here.
  Scenario Outline: A provider's refusal comes back with its reason and its kind
    Given the provider will refuse with status <status> and the reason "<reason>"
    When I ask "show me order 42"
    Then the question fails with status <status> and the reason "<reason>"
    And the failure is of the kind "<kind>"

    Examples:
      | status | reason                      | kind                 |
      | 400    | Please pass a valid API key | the key is refused   |
      | 401    | invalid x-api-key           | the key is refused   |
      | 404    | models/test-model not found | the model is unknown |

  Scenario: A tool's result does not leave the next request on the model's turn
    Given the model will look up the keyspaces first
    And the model will then write a "SELECT" on "shop.orders"
    When I ask "show me order 42"
    Then the request after the lookup ends on the user's turn

  # OpenAI's current models call tools only through its Responses API.
  Scenario: A question to OpenAI that looks up the schema is answered
    Given the provider is OpenAI
    And the model will look up the keyspaces first
    And the model will then write a "SELECT" on "shop.orders"
    When I ask "show me order 42"
    Then the answer is the CQL "SELECT * FROM shop.orders WHERE id = 42;"
    And every request went to "/v1/responses"

  # Cassandra folds a name that is not quoted to lower case, so a keyspace
  # created as "Test" has to be written in quotes, and in the schema's case
  # whatever case the model wrote it in.
  Scenario: A name the schema spells with capitals is quoted in the CQL
    Given the connection's schema also has the table "Test.addresses"
    And the model will write a "SELECT" on "test.addresses"
    When I ask "show me address 42 in Test"
    Then the answer is the CQL:
      """
      SELECT * FROM "Test".addresses WHERE id = 42;
      """

  Scenario: Every row asked for is inserted
    Given the connection's schema also has the table "Test.addresses"
    And the model will write an INSERT of 3 rows into "test.addresses"
    When I ask "insert 3 random entries into Test.addresses"
    Then the answer is the CQL:
      """
      BEGIN BATCH INSERT INTO "Test".addresses (id, total) VALUES (1, 10); INSERT INTO "Test".addresses (id, total) VALUES (2, 20); INSERT INTO "Test".addresses (id, total) VALUES (3, 30); APPLY BATCH;
      """
    And the answer changes data

  # A name the schema does not have is not guessed at: it is written as the
  # model gave it, quoted if it needs to be, and Cassandra reports it.
  Scenario: A name the schema does not have is written as given
    Given the model will write a "SELECT" on "Nowhere.orders"
    When I ask "show me order 42 in Nowhere"
    Then the answer is the CQL:
      """
      SELECT * FROM "Nowhere".orders WHERE id = 42;
      """
