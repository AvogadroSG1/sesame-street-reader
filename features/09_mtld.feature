Feature: MTLD (lexical diversity)
  MTLD follows McCarthy & Jarvis (2010): walk the Words keeping a running
  type-token ratio; each time it drops below 0.72 count one factor and start
  again; the leftover adds a partial factor of (1 - ratio) / (1 - 0.72);
  MTLD is Words divided by factors, averaged over a forward and a backward
  pass. Two Words are the same type when their lowercased lemmas match or
  they are variants of one Canonical Preferred Term. Identifiers, Code Spans
  and numbers take no part, and at least 100 eligible Words are needed.

  Scenario: The Document and each Section of 100 or more eligible Words
    Given a file "doc.md" containing:
      """
      # Long

      Lake tree dog farm farm tree lake road. Lake tree dog road field tree dog road. Tree tree
      failover lamp tree tree dog road. Lake page dog horse lake tree dog road. Lake wall dog
      plate lake tree dog road. Lake tree dog road lake tree dog page. Lake tree dog road lake
      tree dog page. Lake tree dog road lake tree dog road. Page tree dog road lake tree dog
      failover. Horse tree tree road lake tree farm road. Lake tree dog failover tree page dog
      field. Lake lamp failover spoon horse farm dog field. Tree tree dog road lake farm dog
      road. Lake failover field spoon horse lamp dog road. Plate wall road field lake tree dog
      spoon.

      # Short

      Failover cloud chair failover lake tree farm road. Lake failover.
      """
    When I run "cogload --json doc.md"
    Then the exit code is 0
    And the JSON at "sections.0.mtld.status" is "ok"
    And the JSON at "sections.0.mtld.eligible_words" is 120
    And the JSON at "sections.0.mtld.value" is about 7.53
    And the JSON at "sections.1.mtld.status" is "too_short"
    And the JSON at "sections.1.mtld.eligible_words" is 10
    And the JSON at "sections.1.mtld.value" does not exist
    And the JSON at "document.mtld.status" is "ok"
    And the JSON at "document.mtld.eligible_words" is 130
    And the JSON at "document.mtld.value" is about 7.67

  Scenario: Inflected forms are one type
    Given a file "doc.md" containing:
      """
      Lakes tree dog farms farm tree lakes road. Lake trees dog road fields tree dog roads. Tree
      tree failover lamp tree trees dog road. Lakes page dog horses lake tree dogs road. Lake
      walls dog plate lakes tree dog roads. Lake tree dogs road lake trees dog page. Lakes tree
      dog roads lake tree dogs page. Lake trees dog road lakes tree dog roads. Page tree dogs
      road lake trees dog failover. Horses tree tree roads lake tree farms road. Lake trees dog
      failover trees page dog fields. Lake lamp failover spoon horse farms dog field. Trees tree
      dog roads lake farm dogs road. Lake failover field spoon horses lamp dog roads. Plate wall
      roads field lake trees dog spoon.
      """
    When I run "cogload --json doc.md"
    Then the JSON at "document.mtld.eligible_words" is 120
    And the JSON at "document.mtld.value" is about 7.53

  Scenario: Variants of a Canonical Preferred Term are one type
    Given a user config file "vocabulary/engineering.toml" containing:
      """
      [canonical]
      failover = ["fail over"]
      """
    And a file "doc.md" containing:
      """
      Lake tree dog farm farm tree lake road. Lake tree dog road field tree dog road. Tree tree
      fail over lamp tree tree dog road. Lake page dog horse lake tree dog road. Lake wall dog
      plate lake tree dog road. Lake tree dog road lake tree dog page. Lake tree dog road lake
      tree dog page. Lake tree dog road lake tree dog road. Page tree dog road lake tree dog
      failover. Horse tree tree road lake tree farm road. Lake tree dog fail over tree page dog
      field. Lake lamp failover spoon horse farm dog field. Tree tree dog road lake farm dog
      road. Lake fail over field spoon horse lamp dog road. Plate wall road field lake tree dog
      spoon.
      """
    When I run "cogload --json doc.md"
    Then the JSON at "document.mtld.eligible_words" is 120
    And the JSON at "document.mtld.value" is about 7.53

  Scenario: Identifiers, Code Spans and numbers take no part
    Given a file "doc.md" containing:
      """
      Lake tree dog farm farm tree `retry()` lake. Road lake tree dog road field tree dog. Road
      tree tree failover lamp tree tree dog. Road lake page us-east-1 dog horse lake tree. Dog
      road lake wall dog plate lake tree. Dog road lake tree dog road lake tree. 42 dog page
      lake tree dog road lake. Tree dog page lake tree dog road lake. Tree dog road page tree
      p99_latency dog road. Lake tree dog failover horse tree tree road. Lake tree farm road
      lake tree dog failover. Tree page 3.5 dog field lake lamp failover. Spoon horse farm dog
      field tree tree dog. Road lake farm dog road lake failover `retry()`. Field spoon horse
      lamp dog road plate wall. Road field lake tree dog spoon.
      """
    When I run "cogload --json doc.md"
    Then the JSON at "document.mtld.eligible_words" is 120
    And the JSON at "document.mtld.value" is about 7.53

  Scenario: A Document under 100 eligible Words is too short
    Given a file "doc.md" containing:
      """
      Field road lake tree spoon road lake horse. Cloud road lake plate dog road lake tree. Dog
      lamp road tree dog field lake tree. Cloud road lake tree dog road lake tree. Dog road
      cloud tree lake road lake tree. Dog road lake tree tree road chair failover. Dog road lake
      dog dog chair lake tree. Dog plate horse horse road tree lake dog. Dog road lake tree farm
      road page page. Dog farm lake tree dog road plate tree. Dog page lake wall road plate
      chair failover. Cloud field.
      Then us-east-1 and p99_latency and `retry()` and 42 and 3.5 and v1.2 appear.
      """
    When I run "cogload --json doc.md"
    Then the JSON at "document.mtld.status" is "too_short"
    And the JSON at "document.mtld.value" does not exist

  Scenario: The table shows MTLD
    Given a file "doc.md" containing:
      """
      Lake tree dog farm farm tree lake road. Lake tree dog road field tree dog road. Tree tree
      failover lamp tree tree dog road. Lake page dog horse lake tree dog road. Lake wall dog
      plate lake tree dog road. Lake tree dog road lake tree dog page. Lake tree dog road lake
      tree dog page. Lake tree dog road lake tree dog road. Page tree dog road lake tree dog
      failover. Horse tree tree road lake tree farm road. Lake tree dog failover tree page dog
      field. Lake lamp failover spoon horse farm dog field. Tree tree dog road lake farm dog
      road. Lake failover field spoon horse lamp dog road. Plate wall road field lake tree dog
      spoon.
      """
    When I run "cogload doc.md"
    Then stdout contains "MTLD"
    And stdout contains "7.53"
