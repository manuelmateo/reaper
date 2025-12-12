export namespace main {
	
	export class ResultThing {
	    Grid: number[][];
	    S1: string;
	    S2: string;
	
	    static createFrom(source: any = {}) {
	        return new ResultThing(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Grid = source["Grid"];
	        this.S1 = source["S1"];
	        this.S2 = source["S2"];
	    }
	}

}

