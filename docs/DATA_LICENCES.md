# Data licences

The code in this repository is MIT licensed. The data is not.

This is an engineering note, not legal advice. Review the obligations with a
lawyer before serving the data commercially.

## OpenStreetMap

Source: https://www.openstreetmap.org/
Licence: Open Database Licence 1.0 (ODbL)
Text: https://opendatacommons.org/licenses/odbl/1-0/

The gazetteer built from an OpenStreetMap extract is a derivative database.
If you distribute that database, the ODbL share-alike and attribution terms
apply. Results produced from the database are a "Produced Work"; attribution
to OpenStreetMap is still required.

Use this attribution in a user-visible place:

> © OpenStreetMap contributors, available under the Open Database Licence.

The Nigeria PBF is not committed to this repository. Put it in `data/osm/`;
that directory is ignored by Git. `testdata/mini.osm` is a small OSM extract
used by the tests and is covered by the same licence.

## geoBoundaries

Source: https://www.geoboundaries.org/
Licence: Creative Commons Attribution 4.0 (CC BY 4.0)
Text: https://creativecommons.org/licenses/by/4.0/

The ADM1 and ADM2 boundary files in `data/boundaries/` come from
geoBoundaries. Keep the attribution when you redistribute them or a product
built from them.

## What this repository ships

| Path | What | Licence |
| --- | --- | --- |
| `data/boundaries/*.geojson` | geoBoundaries ADM1 and ADM2 | CC BY 4.0 |
| `testdata/mini.osm` | a small OpenStreetMap extract for tests | ODbL |
| `data/osm/*.pbf` | not committed; download it yourself | ODbL |
| everything else | application code and docs | MIT |

## Before a commercial launch

1. Decide whether you distribute the gazetteer database or only serve answers.
2. Put the OSM and geoBoundaries attribution where users can see it.
3. Keep the licence texts with any distributed data.
4. Have the obligations reviewed by someone qualified to do so.
