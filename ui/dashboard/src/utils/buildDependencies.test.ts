/**
 * @jest-environment node
 */
import { execFileSync } from "child_process";

// domutils is used only by build tools, and since 4.x it is ESM only. Jest
// cannot require() ESM, so each script runs in the Node that builds the UI.
const runInNode = (script: string) =>
  JSON.parse(
    execFileSync(process.execPath, ["-e", script], {
      encoding: "utf8",
      stdio: ["ignore", "pipe", "pipe"],
    }),
  );

describe("domutils in the build tools", () => {
  test("the build tools that require domutils still work with it", () => {
    const result = runInNode(`
      const PrettyError = require("pretty-error");
      const { optimize } = require("svgo");
      const { parseFeed } = require("htmlparser2");

      // html-webpack-plugin reports a build error through pretty-error, whose
      // renderer matches its styles with css-select, which reads domutils.
      const error = new PrettyError()
        .withoutColors()
        .render(new Error("the build broke"));

      const svg = optimize(
        '<svg xmlns="http://www.w3.org/2000/svg"><style>.a{fill:red}</style><path class="a" d="M0 0h1v1z"/></svg>',
      ).data;

      const feed = parseFeed(
        "<rss><channel><title>news</title><item><title>first</title></item></channel></rss>",
        { xmlMode: true },
      );

      process.stdout.write(
        JSON.stringify({ error, svg, item: feed.items[0].title }),
      );
    `);

    expect(result.error).toContain("the build broke");
    expect(result.svg).toContain('style="fill:red"');
    expect(result.item).toBe("first");
  });

  test("nested feed items do not multiply media objects", () => {
    const counts = runInNode(`
      const { parseDocument, DomUtils } = require("htmlparser2");
      const depth = 20;
      const xml =
        "<rss><channel>" +
        '<item><media:content url="a"/>'.repeat(depth) +
        "</item>".repeat(depth) +
        "</channel></rss>";
      const feed = DomUtils.getFeed(
        parseDocument(xml, { xmlMode: true }).children,
      );
      process.stdout.write(
        JSON.stringify(feed.items.map((item) => item.media.length)),
      );
    `);

    // GHSA-67qx-9g9r-35qr: an affected version returns one item per level, each
    // holding the media of every level below it (210 objects for 20 elements).
    expect(counts).toEqual([20]);
  });
});
