# Test Run Guide

## Quick Test

To test the application, run:

```bash
./rent-melbourne.exe
```

Then follow the prompts:

### Sample Test Input

1. **University**: Enter `1` (University of Melbourne)
2. **Campus**: Enter `1` (Parkville Campus)
3. **Accommodation Type**: Enter `1,2` (Shared and Private rooms)
4. **Minimum Price**: Enter `150`
5. **Maximum Price**: Enter `350`
6. **Bills Included**: Enter `y`
7. **Additional Requirements**: Enter `quiet study environment, good wifi`

### Expected Results

You should see:
- A list of matching accommodations
- Match scores for each listing
- Reasons why each accommodation matches your criteria
- (With API key) Detailed AI analysis and recommendations

## Testing with AI

To test AI recommendations:

1. Set your API key:
   ```bash
   # Windows PowerShell
   $env:ANTHROPIC_API_KEY="your_api_key_here"

   # Windows CMD
   set ANTHROPIC_API_KEY=your_api_key_here
   ```

2. Run the application:
   ```bash
   ./rent-melbourne.exe
   ```

3. You should see detailed AI-powered analysis after the results

## Testing Different Scenarios

### Budget Student (Shared Room)
- University: Victoria University
- Type: Shared
- Budget: $150-$200
- Bills: Yes

### International Student (Private Room)
- University: Monash University
- Campus: Clayton
- Type: Private
- Budget: $250-$300
- Bills: Yes

### Premium Student (Studio)
- University: University of Melbourne
- Type: Studio, Apartment
- Budget: $400-$600
- Bills: Any

## Verification Checklist

- [ ] Application starts without errors
- [ ] Can select university and campus
- [ ] Can select accommodation types
- [ ] Budget validation works
- [ ] Search returns results
- [ ] Results display correctly
- [ ] Match scores are calculated
- [ ] Contact information is shown
- [ ] AI analysis works (with API key)
- [ ] Graceful fallback without API key
