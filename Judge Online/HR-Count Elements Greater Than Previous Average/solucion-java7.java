import java.io.*;
import java.math.*;
import java.security.*;
import java.text.*;
import java.util.*;
import java.util.concurrent.*;
import java.util.regex.*;



class Result {

    /*
     * Complete the 'countResponseTimeRegressions' function below.
     *
     * The function is expected to return an INTEGER.
     * The function accepts INTEGER_ARRAY responseTimes as parameter.
     */

    public static int countResponseTimeRegressions(List<Integer> responseTimes) {
    // Write your code here

        // Ini
        int count = 0; // Count
        int total = responseTimes.size();

        if (total > 1) {
            // Write your code here
            // Variable
            // Value := responseTimes

            double sum = Double.valueOf(responseTimes.get(0));
            double ave = sum;

            // Process
            // Recept value
            for(int i = 1; i < total; i++) {
                double val = Double.valueOf(responseTimes.get(i));

                if (val > ave) {
                    count++;
                }

                sum = sum + val;
                ave = sum / Double.valueOf(i+1);
            }
        }

        return count;

    }

}

public class Solution {
    public static void main(String[] args) throws IOException {
        BufferedReader bufferedReader = new BufferedReader(new InputStreamReader(System.in));

        int responseTimesCount = Integer.parseInt(bufferedReader.readLine().trim());

        List<Integer> responseTimes = new ArrayList<>();

        for (int i = 0; i < responseTimesCount; i++) {
            int responseTimesItem = Integer.parseInt(bufferedReader.readLine().trim());
            responseTimes.add(responseTimesItem);
        }

        int result = Result.countResponseTimeRegressions(responseTimes);

        System.out.println(result);

        bufferedReader.close();
    }
}
