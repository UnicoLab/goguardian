# Add a rule in Studio

Open a terminal in your project and run **`guardgo studio`**. Your browser connects to the checker on this computer. Keep that terminal open while you work.

## See the effect of one change

1. Open **Add a rule → Require a file** and enter `CONTRIBUTING.md`.
2. Select **Add to draft**, then **Test draft**. Results show the file, the rule and a suggested fix.
3. Select **Show rule** beside a finding to jump back to its node. Edit the path, or fix the file in your own editor and test again.
4. Choose **Save draft**. The next time you open Studio in this project, your draft is there.

**Ready for the team?** Choose **Project files → Use as project policy**. Studio asks for confirmation, saves the policy and keeps the previous copy. Commit the policy through your normal review process.

## Read the rule map

The left column is the project, the middle column contains rules, and the right column shows what the selected rule applies to. Search by filename or instruction. Use **Undo** to reverse the last draft change.

Select **Architecture layers** to connect two existing layers. Select the layer that imports, choose an **Allowed layer**, then click **Connect**. The connection changes the policy’s allowed dependencies. Select a connected layer to inspect its own rules. A standard can also link to a configured independent check where its severity permits it.

Use **Compare with project policy** in Results to see which findings a draft introduced or removed. Removing a rule can remove a finding even when no code changed. **Pending** means an independent command still needs to run. Studio never runs imported executable plugins or validation commands during a test.

## Open an existing policy

In **Project files**, choose a JSON or YAML file. Test it, then use **Save draft** or **Use as project policy**. If someone changed the file outside Studio, Studio preserves it and asks you to reload. Download your editor copy first if you want to keep both.

## Other ways to work

| Situation | Command |
|---|---|
| You prefer a keyboard or SSH | `guardgo tui` opens the terminal editor. Use **Enter** to choose, **r** to preview and **e**, then **Enter**, to save the shared project draft. |
| Your browser didn’t open | `guardgo studio --serve` prints a private loopback URL. Open it on the same machine. |
| You need a portable HTML copy | `guardgo studio --out studio.html --with-results` writes an offline editor with findings from that moment. |
| You’re using the public demo | Explore the sample rules and results. The local app is needed to test your own files. |

See [everyday commands](EVERYDAY.md) for the draft, report and backup locations.
