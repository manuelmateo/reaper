# Notes

## Q's
1. what is scatter plot?

## Terms:
- Size of Exact Chunk (SEC):
- Line Bias (LB): the size of the non-matching gap between two consecutive exact chunks
- Size of Duplication Chain:

## Steps for dedup
### Phase zero: Constraints
In order to constrain the duplication chain’s proportions,
we will impose the following thresholds:
- a minimum SDC, whose task is to ensure that the total length of the duplication chain is large enough to
qualify it as significant,
- a minimum SEC, in order to avoid detecting duplication chains containing “duplication crumbs” i.e., very
small duplicated code fragments,
- a maximum LB, which quantifies the “neighborhood”
aspect as it will make sure that the consecutive pieces
of the chain are not too far from each other


### Phase one: Code Preprocessing
The first phase starts by
- reading the source-files line by line
- eliminating the white spaces, so that the various indentation styles would not make any difference.
- Then we eliminate noise (i.e., lines of code made of syntactic elements like a single closing brace or empty lines),
  which is defined in a file in form of a set of regular expressions.
- An optional feature, and at the same time the only language-dependent part of our approach, is the possibility to ignore comments in the analysis process.

This phase provides a set of relevant (noise free) lines of code in a raw form (without white spaces).

### Phase two: Populate the scatter plot
As in a regular scatter-plot approach, we:
- compare every line of code (specifically, relevant code) with every line of code in the project.
- Every matrix cell M[i,j] will store the result of the comparison between the relevant line i and the relevant line j.
- As a result of this comparison, the matrix will be divided in two symmetric areas, around the main diagonal.
- Our approach works with only one half of the matrix (excluding the diagonal) to avoid storing redundant information.

### Phase three: Build the dup chains

```
procedure BuildDupChains(Area)
  for every line L in the Area
    for every M[L,C] marked as unused
      create list of coordinates CList;
      add M(L,C) coordinates to CList;
      while GetNextCoordinate(C,L) is valid
        add its coordinates to CList;
        update SEC
      end while
      if SEC < minimum SEC threshold
        remove the coordinates of the last exact chunk from CList;
      end if
      if SDC(CList) > minimum SDC
        chain := CreateDupChain(CList);
        add chain to LocalResultList;
      end if
    end for
  end for
return LocalResultList;
end procedure

procedure PopulateScatterPlot(Area)
  for every line L in Area
    for every column C in Area,
      starting with L+1
      if code(L) matches code(C)
        then mark M[L,C] as unused;
      end if
    end for
  end for
end procedure

program DuplicationDetection
  for every entity E[i] in the project
    for every entity E[j], with j>i+1
      Area := area between E[i] and E[j];
      PopulateScatterPlot(Area);
      L := BuildDupChains(Area);
      add list L to ResultList;
      end for
      end for
      return ResultList;
end program
```
