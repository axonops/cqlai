# The public pkg/ai facade turns a question into CQL and hands it back to the
# caller; it never runs what it writes.
#
# The model is a fake that speaks the OpenAI chat completions API and answers
# from a script, so every scenario runs the real conversation, tool calls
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
