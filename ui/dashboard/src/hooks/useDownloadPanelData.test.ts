import useDownloadPanelData from "./useDownloadPanelData";
import { act, renderHook } from "@testing-library/react";
import { saveAs } from "file-saver";

// Runs the real react-papaparse and papaparse, and stubs only the file save and
// the dashboard context.

jest.mock("file-saver", () => ({ saveAs: jest.fn() }));
jest.mock("./useDashboardState", () => ({
  useDashboardState: () => ({ selectedDashboard: undefined }),
}));

// jsdom's Blob has no text(), so read it through a FileReader
const readBlob = (blob: Blob) =>
  new Promise<string>((resolve) => {
    const reader = new FileReader();
    reader.onload = () => resolve(reader.result as string);
    reader.readAsText(blob);
  });

test("the CSV download quotes delimiters, quotes, line breaks and JSON", async () => {
  const { result } = renderHook(() =>
    useDownloadPanelData({
      dashboard: "mod.dashboard.test",
      panel_type: "table",
    } as any),
  );

  await act(async () => {
    await result.current.download({
      columns: [
        { name: "name", data_type: "TEXT" },
        { name: "count", data_type: "INT8" },
        { name: "tags", data_type: "JSONB" },
      ],
      rows: [
        { name: "plain", count: 0, tags: { a: "x,y" } },
        { name: 'say "hi", then\ngo', count: null, tags: null },
        { name: " padded ", count: -2, tags: ["=1"] },
      ],
    });
  });

  const [blob, filename] = (saveAs as unknown as jest.Mock).mock.calls[0];
  expect(await readBlob(blob)).toBe(
    [
      "name,count,tags",
      'plain,0,"{""a"":""x,y""}"',
      '"say ""hi"", then\ngo",,null',
      '" padded ",-2,"[""=1""]"',
    ].join("\r\n"),
  );
  expect(filename).toMatch(/^mod_dashboard_test_table_\d{8}T\d{6}\.csv$/);
});
