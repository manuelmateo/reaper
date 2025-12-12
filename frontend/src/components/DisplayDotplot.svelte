<script lang="ts">
    let props = $props();
</script>

<div class="container" style="max-width: 100%; max-height: 1000px;">
    <div style="max-width: 100%; overflow: auto;">
        <table>
            <thead>
                <tr>
                    <th scope="col"></th>
                    {#each props.result.S1.split("\n") as word}
                        <th scope="col">{word}</th>
                    {/each}
                </tr>
            </thead>
            <tbody>
                {#each props.result.S2.split("\n") as word, i}
                    <tr>
                        <th scope="row">{word}</th>
                        {#each props.result.Grid[i] as res, j}
                            <!-- <td>{result.Grid[i][j] === 4 ? " " : result.Grid[i][j]}</td> -->
                            {#if res === 3}
                                <td style="background-color: yellow;">3</td>
                            {:else if res === 0}
                                <td style="background-color: green;">0</td>
                            {:else}
                                <td></td>
                            {/if}
                        {/each}
                    </tr>
                {/each}
            </tbody>
        </table>
    </div>
</div>
