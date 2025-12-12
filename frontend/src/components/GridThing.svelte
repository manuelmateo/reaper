<script lang="ts">
    import { DoInternalsTest } from "../../wailsjs/go/main/App.js";
    import { main } from "../../wailsjs/go/models.js";
    import DisplayDotplot from "./DisplayDotplot.svelte";

    let dummy_obj = new main.ResultThing();
    dummy_obj.Grid = [[]];
    dummy_obj.S1 = "";
    dummy_obj.S2 = "";

    let result: main.ResultThing = $state(dummy_obj);

    $effect(() => {
        DoInternalsTest().then((r) => {
            console.log(r.Grid[0].length);

            result = r;
            console.log(r);
        });
        console.log("did thing");
    });
</script>

<DisplayDotplot {result} />
