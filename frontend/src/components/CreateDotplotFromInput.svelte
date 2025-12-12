<script lang="ts">
    // import { CustomizedTest } from "../../wailsjs/go/main/App.js";
    import { CustomizedTest } from "../../wailsjs/go/main/App.js";

    import { main } from "../../wailsjs/go/models.js";
    import DisplayDotplot from "./DisplayDotplot.svelte";

    let src1 = $state("");
    let src2 = $state("");

    let dummy_obj = new main.ResultThing();
    dummy_obj.Grid = [[]];
    dummy_obj.S1 = "";
    dummy_obj.S2 = "";

    let result: main.ResultThing = $state(dummy_obj);

    $effect(() => {
        CustomizedTest(src1, src2).then((r) => {
            console.log(r);
            result = r;
        });
    });
</script>

<div style="display: flex">
    <textarea bind:value={src1}></textarea>
    <textarea bind:value={src2}></textarea>
</div>

<DisplayDotplot {result} />
