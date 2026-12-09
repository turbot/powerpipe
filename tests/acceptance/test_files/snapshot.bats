load "$LIB_BATS_ASSERT/load.bash"
load "$LIB_BATS_SUPPORT/load.bash"
source "$FILE_PATH/snapshot_delete.sh"

# These tests publish to Turbot Pipes and skip unless the SPIPETOOLS_TOKEN env var is set:
# locally, and on every pull request, whose jobs get no secret. CI runs them after a merge,
# in the cloud_test job of .github/workflows/11-test-acceptance.yaml.

function setup() {
  if [[ -z "${SPIPETOOLS_TOKEN}" ]]; then
    skip
  fi
  snapshot_url=""
}

# Runs after every test, including failing ones. Deleting the snapshot inline at
# the end of a test only happened when every assertion passed, so any failure
# after the upload left the snapshot behind in the workspace for good.
function teardown() {
  rm -f output.*

  # a delete the API does not answer 2xx fails the test, so a delete that stops working shows
  if [[ -n "${snapshot_url}" ]]; then
    snapshot_delete "$snapshot_url"
  fi
}

@test "snapshot mode - query output csv" {
  cd $FILE_PATH/test_data/mods/functionality_test_mod

  powerpipe query run static_query2 --snapshot --output csv --pipes-token $SPIPETOOLS_TOKEN --snapshot-location turbot-ops/clitesting > output.csv

  # extract the snapshot url from the output
  url=$(grep -o 'http[^"]*' output.csv)
  echo $url

  # teardown deletes the snapshot whatever the assertions below do
  snapshot_url=$url

  # checking for OS type, since sed command is different for linux and OSX
  # removing the 15th line, since it contains snapshot upload link, which will be different in each run
  if [[ "$OSTYPE" == "darwin"* ]]; then
    run sed -i ".csv" "15d" output.csv
  else
    run sed -i "15d" output.csv
  fi
  cat output.csv

  assert_equal "$(cat output.csv)" "$(cat $TEST_DATA_DIR/expected_static_query_csv_snapshot_mode.csv)"
}

@test "snapshot mode - query output json" {
  skip "cannot compare json output as it contains duration."
  cd $FILE_PATH/test_data/mods/functionality_test_mod

  powerpipe query run static_query2 --snapshot --output json --pipes-token $SPIPETOOLS_TOKEN --snapshot-location turbot-ops/clitesting > output.json

  # extract the snapshot url from the output
  url=$(grep -o 'http[^"]*' output.json)
  echo $url

  # teardown deletes the snapshot whatever the assertions below do
  snapshot_url=$url

  # checking for OS type, since sed command is different for linux and OSX
  # removing the 64th line, since it contains snapshot upload link, which will be different in each run
  if [[ "$OSTYPE" == "darwin"* ]]; then
    run sed -i ".csv" "64d" output.json
  else
    run sed -i "64d" output.json
  fi
  cat output.json

  assert_equal "$(cat output.json)" "$(cat $TEST_DATA_DIR/expected_static_query_json_snapshot_mode.json)"
}

@test "snapshot mode - query output table" {
  cd $FILE_PATH/test_data/mods/functionality_test_mod

  powerpipe query run static_query2 --snapshot --output table --pipes-token $SPIPETOOLS_TOKEN --snapshot-location turbot-ops/clitesting > output.txt

  # extract the snapshot url from the output
  url=$(grep -o 'http[^"]*' output.txt)
  echo $url

  # teardown deletes the snapshot whatever the assertions below do
  snapshot_url=$url

  # checking for OS type, since sed command is different for linux and OSX
  # removing the 18th line, since it contains snapshot upload link, which will be different in each run
  if [[ "$OSTYPE" == "darwin"* ]]; then
    run sed -i ".csv" "18d" output.txt
  else
    run sed -i "18d" output.txt
  fi
  cat output.txt

  assert_equal "$(cat output.txt)" "$(cat $TEST_DATA_DIR/expected_static_query_table_snapshot_mode.txt)"
}
